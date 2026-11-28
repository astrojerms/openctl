package client

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"maps"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

var debugEnabled = os.Getenv("OPENCTL_DEBUG") != ""

func debugf(format string, args ...any) {
	if debugEnabled {
		fmt.Fprintf(os.Stderr, "[proxmox-debug] "+format+"\n", args...)
	}
}

// ErrNotFound is the sentinel returned by the lookup helpers (GetVM,
// GetNode, GetTemplate) when Proxmox is reachable but has no resource with
// the requested name. Callers use errors.Is(err, ErrNotFound) to tell a
// genuine "does not exist" apart from a transient failure (network timeout,
// API 5xx). Collapsing the two — treating any error as "not found" — is a
// correctness hazard: a reconcile would recreate a VM that is actually
// still there, and Apply would clone a duplicate.
var ErrNotFound = errors.New("not found")

// APIError preserves the HTTP status independently of the untrusted response body.
// Callers exposing diagnostics must classify HTTPStatusCode, not forward Error().
type APIError struct {
	StatusCode int
	Body       string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("API error (status %d): %s", e.StatusCode, e.Body)
}

func (e *APIError) HTTPStatusCode() int { return e.StatusCode }

// Client is a Proxmox API client
type Client struct {
	endpoint                 string
	tokenID                  string
	tokenSecret              string
	httpClient               *http.Client
	snippetSSHHosts          map[string]string
	snippetSSHUser           string
	snippetSSHIdentityFile   string
	snippetSSHKnownHostsFile string
}

// TLSOptions configures certificate verification for a Proxmox HTTPS endpoint.
// CAFile adds a controller-local PEM bundle to the operating system trust roots.
// InsecureSkipVerify explicitly disables certificate verification; it cannot be
// combined with CAFile and never permits plaintext HTTP.
type TLSOptions struct {
	CAFile             string
	InsecureSkipVerify bool
}

// ValidateEndpoint applies the same startup checks used by New without opening
// files or contacting a provider. Console saves must not persist a fatal URL.
func ValidateEndpoint(endpoint string) error {
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.Opaque != "" {
		return errors.New("proxmox endpoint must be an absolute HTTPS URL")
	}
	if u.User != nil || u.RawQuery != "" || u.ForceQuery || strings.Contains(endpoint, "#") {
		return errors.New("proxmox endpoint must not contain credentials, a query, or a fragment")
	}
	if strings.HasSuffix(u.Host, ":") {
		return errors.New("proxmox endpoint has an invalid port")
	}
	if port := u.Port(); port != "" {
		n, err := strconv.Atoi(port)
		if err != nil || n < 1 || n > 65535 {
			return errors.New("proxmox endpoint has an invalid port")
		}
	}
	if strings.HasPrefix(u.Host, "[") && net.ParseIP(u.Hostname()) == nil {
		return errors.New("proxmox endpoint has an invalid IP address")
	}
	return nil
}

// New creates a Proxmox client with API token authentication and verified HTTPS.
// Endpoint and trust configuration are validated before any network request.
func New(endpoint, tokenID, tokenSecret string, options TLSOptions) (*Client, error) {
	if err := ValidateEndpoint(endpoint); err != nil {
		return nil, err
	}
	if options.CAFile != "" && options.InsecureSkipVerify {
		return nil, errors.New("proxmox CA file and insecure certificate verification are mutually exclusive")
	}
	tlsConfig := &tls.Config{
		MinVersion:         tls.VersionTLS12,
		InsecureSkipVerify: options.InsecureSkipVerify, // Explicit HTTPS-only opt-in.
	}
	if options.CAFile != "" {
		bundle, err := os.ReadFile(options.CAFile)
		if err != nil {
			return nil, fmt.Errorf("read Proxmox CA bundle: %w", err)
		}
		roots, err := x509.SystemCertPool()
		if err != nil {
			return nil, fmt.Errorf("load system certificate roots: %w", err)
		}
		count := 0
		for rest := bytes.TrimSpace(bundle); len(rest) > 0; {
			if !bytes.HasPrefix(rest, []byte("-----BEGIN CERTIFICATE-----")) {
				return nil, errors.New("proxmox CA bundle contains invalid certificate PEM")
			}
			block, remaining := pem.Decode(rest)
			if block == nil || block.Type != "CERTIFICATE" || len(block.Headers) != 0 {
				return nil, errors.New("proxmox CA bundle contains invalid certificate PEM")
			}
			// Decode may otherwise skip a malformed block before a valid one.
			consumed := rest[:len(rest)-len(remaining)]
			if bytes.Count(consumed, []byte("-----BEGIN ")) != 1 {
				return nil, errors.New("proxmox CA bundle contains invalid certificate PEM")
			}
			cert, err := x509.ParseCertificate(block.Bytes)
			if err != nil {
				return nil, fmt.Errorf("parse Proxmox CA certificate: %w", err)
			}
			roots.AddCert(cert)
			count++
			rest = bytes.TrimSpace(remaining)
		}
		if count == 0 {
			return nil, errors.New("proxmox CA bundle contains no certificates")
		}
		tlsConfig.RootCAs = roots
	}
	return &Client{
		endpoint:    strings.TrimRight(endpoint, "/"),
		tokenID:     tokenID,
		tokenSecret: tokenSecret,
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
			CheckRedirect: func(req *http.Request, _ []*http.Request) error {
				return &APIError{StatusCode: req.Response.StatusCode, Body: "Proxmox API redirects are not permitted"}
			},
			Transport: &http.Transport{
				TLSClientConfig: tlsConfig,
				// Bound offline-host TCP connects separately from requests.
				DialContext: (&net.Dialer{Timeout: 5 * time.Second}).DialContext,
			},
		},
	}, nil
}

// Node represents a Proxmox cluster member as returned by /api2/json/nodes.
// All capacity numbers are bytes; CPU is fractional usage (0..1) over MaxCPU
// total cores.
type Node struct {
	Node    string  `json:"node"`
	Status  string  `json:"status"`
	CPU     float64 `json:"cpu"`
	MaxCPU  int     `json:"maxcpu"`
	Mem     int64   `json:"mem"`
	MaxMem  int64   `json:"maxmem"`
	Disk    int64   `json:"disk"`
	MaxDisk int64   `json:"maxdisk"`
	Uptime  int64   `json:"uptime"`
	Level   string  `json:"level"`
}

// ListNodes returns all cluster members with their observed status and
// capacity. Used by the ProxmoxNode resource — atomic providers that only
// need node names (e.g. ListVMs's fan-out) use the lighter listNodes().
func (c *Client) ListNodes(ctx context.Context) ([]*Node, error) {
	resp, err := c.get(ctx, "/api2/json/nodes")
	if err != nil {
		return nil, err
	}
	var result struct {
		Data []*Node `json:"data"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to parse nodes: %w", err)
	}
	return result.Data, nil
}

// NodeStorage is a storage pool available on a node, as returned by
// /nodes/<node>/storage.
type NodeStorage struct {
	Storage   string `json:"storage"` // storage ID (e.g. "local-lvm")
	Type      string `json:"type"`    // backend type (e.g. "lvmthin", "dir")
	Content   string `json:"content"` // comma-separated content types (e.g. "images,rootdir")
	Active    int    `json:"active"`  // 1 when the storage is online
	Total     int64  `json:"total"`
	Available int64  `json:"avail"`
}

// ListNodeStorages returns the storage pools configured on a node. Used to
// populate storage dropdowns in the UI form. Returns only active storages.
func (c *Client) ListNodeStorages(ctx context.Context, node string) ([]*NodeStorage, error) {
	resp, err := c.get(ctx, fmt.Sprintf("/api2/json/nodes/%s/storage", node))
	if err != nil {
		return nil, err
	}
	var result struct {
		Data []*NodeStorage `json:"data"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to parse node storage: %w", err)
	}
	out := make([]*NodeStorage, 0, len(result.Data))
	for _, s := range result.Data {
		if s.Active == 0 {
			continue
		}
		out = append(out, s)
	}
	return out, nil
}

// storageSupportsSnippets reports whether a storage lists the "snippets"
// content type — required to host cloud-init user/vendor-data. LVM-backed
// stores (local-lvm, etc.) can't; a "dir" store like "local" typically can.
func storageSupportsSnippets(s *NodeStorage) bool {
	for c := range strings.SplitSeq(s.Content, ",") {
		if strings.TrimSpace(c) == "snippets" {
			return true
		}
	}
	return false
}

// PickSnippetsStorage chooses a storage that can hold cloud-init snippets from a
// node's storage list. It prefers `preferred` when that storage exists and is
// snippets-capable; otherwise it returns the first snippets-capable storage
// (sorted by ID for determinism). ok is false when the node has none — callers
// should fail fast at create time rather than after a long IP-discovery wait.
// Pure (no network) so it is unit-testable independent of the API.
func PickSnippetsStorage(storages []*NodeStorage, preferred string) (storage string, ok bool) {
	var capable []string
	for _, s := range storages {
		if !storageSupportsSnippets(s) {
			continue
		}
		if s.Storage == preferred {
			return preferred, true
		}
		capable = append(capable, s.Storage)
	}
	if len(capable) == 0 {
		return "", false
	}
	sort.Strings(capable)
	return capable[0], true
}

// NodeBridge is a network bridge on a node, as returned by
// /nodes/<node>/network?type=bridge.
type NodeBridge struct {
	Iface   string `json:"iface"`  // interface name (e.g. "vmbr0")
	Active  int    `json:"active"` // 1 when the bridge is up
	Address string `json:"address"`
}

// ListNodeBridges returns the network bridges configured on a node. Used to
// populate bridge dropdowns in the UI form.
func (c *Client) ListNodeBridges(ctx context.Context, node string) ([]*NodeBridge, error) {
	resp, err := c.get(ctx, fmt.Sprintf("/api2/json/nodes/%s/network?type=bridge", node))
	if err != nil {
		return nil, err
	}
	var result struct {
		Data []*NodeBridge `json:"data"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to parse node bridges: %w", err)
	}
	return result.Data, nil
}

// GetNode returns a single cluster member by name. Returns an error wrapping
// ErrNotFound when Proxmox is reachable but has no node with that name;
// propagates the underlying error verbatim on a transient failure.
func (c *Client) GetNode(ctx context.Context, name string) (*Node, error) {
	nodes, err := c.ListNodes(ctx)
	if err != nil {
		return nil, err
	}
	for _, n := range nodes {
		if n.Node == name {
			return n, nil
		}
	}
	return nil, fmt.Errorf("node %q: %w", name, ErrNotFound)
}

// VM represents a Proxmox VM
type VM struct {
	VMID      int     `json:"vmid"`
	Name      string  `json:"name"`
	Status    string  `json:"status"`
	Mem       int64   `json:"mem"`
	MaxMem    int64   `json:"maxmem"`
	Disk      int64   `json:"disk"`
	MaxDisk   int64   `json:"maxdisk"`
	CPU       float64 `json:"cpu"`
	CPUs      int     `json:"cpus"`
	Uptime    int64   `json:"uptime"`
	Node      string  `json:"node"`
	Template  int     `json:"template"`
	NetIn     int64   `json:"netin"`
	NetOut    int64   `json:"netout"`
	DiskRead  int64   `json:"diskread"`
	DiskWrite int64   `json:"diskwrite"`
}

// VMConfig represents VM configuration
type VMConfig struct {
	Name      string         `json:"name"`
	Cores     int            `json:"cores"`
	Sockets   int            `json:"sockets"`
	Memory    int            `json:"memory"`
	Boot      string         `json:"boot"`
	OSType    string         `json:"ostype"`
	SCSI0     string         `json:"scsi0"`
	Net0      string         `json:"net0"`
	IDE2      string         `json:"ide2"`
	IPConfig0 string         `json:"ipconfig0"`
	CIUser    string         `json:"ciuser"`
	SSHKeys   string         `json:"sshkeys"`
	Raw       map[string]any `json:"-"`
}

// UnmarshalJSON preserves the full configuration while accepting Proxmox's
// integer fields as either JSON integers or decimal integer strings.
func (config *VMConfig) UnmarshalJSON(data []byte) error {
	type plainVMConfig VMConfig
	var decoded struct {
		plainVMConfig
		Cores   json.RawMessage `json:"cores"`
		Sockets json.RawMessage `json:"sockets"`
		Memory  json.RawMessage `json:"memory"`
	}
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	if err := json.Unmarshal(data, &decoded.Raw); err != nil {
		return err
	}
	if decoded.Raw == nil {
		return errors.New("VM config must be a JSON object")
	}
	for _, field := range []struct {
		name  string
		value json.RawMessage
		dest  *int
	}{
		{"cores", decoded.Cores, &decoded.plainVMConfig.Cores},
		{"sockets", decoded.Sockets, &decoded.plainVMConfig.Sockets},
		{"memory", decoded.Memory, &decoded.plainVMConfig.Memory},
	} {
		if len(field.value) == 0 {
			continue
		}
		text := string(field.value)
		if field.value[0] == '"' {
			if err := json.Unmarshal(field.value, &text); err != nil {
				return fmt.Errorf("invalid VM config %s: %w", field.name, err)
			}
		}
		value, err := strconv.ParseInt(text, 10, strconv.IntSize)
		if err != nil {
			return fmt.Errorf("invalid VM config %s: %w", field.name, err)
		}
		*field.dest = int(value)
	}
	*config = VMConfig(decoded.plainVMConfig)
	return nil
}

// Template represents a VM template
type Template struct {
	VMID   int    `json:"vmid"`
	Name   string `json:"name"`
	Node   string `json:"node"`
	Status string `json:"status"`
}

// ListVMs lists all VMs across all nodes
func (c *Client) ListVMs(ctx context.Context) ([]*VM, error) {
	debugf("ListVMs: fetching nodes from %s", c.endpoint)
	nodes, err := c.listNodes(ctx)
	if err != nil {
		debugf("ListVMs: failed to list nodes: %v", err)
		return nil, err
	}
	debugf("ListVMs: found %d nodes: %v", len(nodes), nodes)

	var allVMs []*VM
	for _, node := range nodes {
		debugf("ListVMs: fetching VMs from node %s", node)
		vms, err := c.ListNodeVMs(ctx, node)
		if err != nil {
			return nil, fmt.Errorf("list VMs on node %q: %w", node, err)
		}
		debugf("ListVMs: found %d VMs on node %s", len(vms), node)
		for _, vm := range vms {
			debugf("ListVMs: VM vmid=%d name=%s template=%d status=%s", vm.VMID, vm.Name, vm.Template, vm.Status)
			allVMs = append(allVMs, vm)
		}
	}

	debugf("ListVMs: total VMs found: %d", len(allVMs))
	return allVMs, nil
}

// GetVM gets a specific VM by name. Returns an error wrapping ErrNotFound
// when Proxmox is reachable but has no VM with that name; propagates the
// underlying error verbatim on a transient failure so callers don't mistake
// an outage for a missing VM.
func (c *Client) GetVM(ctx context.Context, name string) (*VM, error) {
	vms, err := c.ListVMs(ctx)
	if err != nil {
		return nil, err
	}

	for _, vm := range vms {
		if vm.Name == name {
			return vm, nil
		}
	}

	return nil, fmt.Errorf("VM %q: %w", name, ErrNotFound)
}

// GetVMConfig gets the configuration for a VM
func (c *Client) GetVMConfig(ctx context.Context, node string, vmid int) (*VMConfig, error) {
	path := fmt.Sprintf("/api2/json/nodes/%s/qemu/%d/config", node, vmid)
	resp, err := c.get(ctx, path)
	if err != nil {
		return nil, err
	}

	var result struct {
		Data *VMConfig `json:"data"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to parse VM config: %w", err)
	}

	if result.Data == nil {
		return nil, errors.New("missing VM config data")
	}
	return result.Data, nil
}

// CreateVM creates a new VM with the given parameters
func (c *Client) CreateVM(ctx context.Context, node string, params map[string]any) (int, error) {
	nextID, err := c.getNextVMID(ctx)
	if err != nil {
		return 0, err
	}

	params["vmid"] = nextID

	path := fmt.Sprintf("/api2/json/nodes/%s/qemu", node)
	_, err = c.post(ctx, path, params)
	if err != nil {
		return 0, err
	}

	return nextID, nil
}

// CreateVMFromImage creates a new VM and imports a disk image using a two-step process.
// Step 1: Create VM with basic config (no disk)
// Step 2: Import the disk using the config endpoint (which properly handles paths)
//
// This approach allows using arbitrary filesystem paths for the source image.
// Returns vmid and any task UPID for the import operation.
func (c *Client) CreateVMFromImage(ctx context.Context, node string, name string, imageStorage string, imageFile string, contentType string, targetStorage string, params map[string]any) (int, string, error) {
	nextID, err := c.getNextVMID(ctx)
	if err != nil {
		return 0, "", err
	}

	// Determine target storage for the disk
	diskStorage := targetStorage
	if diskStorage == "" {
		diskStorage = imageStorage
	}

	// Step 1: Create VM with basic config but NO disk
	createParams := map[string]any{
		"vmid": nextID,
		"name": name,
	}
	for k, v := range params {
		// Copy all params except disk-related ones (we'll add disk in step 2)
		if k != "scsi0" && k != "sata0" && k != "ide0" && k != "virtio0" {
			createParams[k] = v
		}
	}

	// Set scsihw if not specified (virtio-scsi-pci is recommended for cloud images)
	if _, hasScsihw := createParams["scsihw"]; !hasScsihw {
		createParams["scsihw"] = "virtio-scsi-pci"
	}

	debugf("CreateVMFromImage: Step 1 - creating VM %d with params: %v", nextID, createParams)

	path := fmt.Sprintf("/api2/json/nodes/%s/qemu", node)
	_, err = c.post(ctx, path, createParams)
	if err != nil {
		return 0, "", fmt.Errorf("failed to create VM: %w", err)
	}

	// Step 2: Import the disk using the config endpoint
	// Build the import-from path
	var importPath string
	if strings.HasPrefix(imageFile, "/") {
		// Absolute path provided - use as-is
		// Note: This requires root privileges which API tokens don't have
		importPath = imageFile
	} else if strings.Contains(imageFile, ":") {
		// Full volume ID provided (e.g., "local:iso/image.img") - use as-is
		importPath = imageFile
	} else {
		// Build volume ID from storage + contentType + filename
		// For import to work, we need to use a volume ID format
		if contentType == "" {
			contentType = "iso"
		}
		importPath = fmt.Sprintf("%s:%s/%s", imageStorage, contentType, imageFile)
	}

	// Configure the disk with import-from
	// Format: <storage>:0,import-from=<path>
	diskConfig := fmt.Sprintf("%s:0,import-from=%s", diskStorage, importPath)

	configParams := map[string]any{
		"scsi0": diskConfig,
	}

	debugf("CreateVMFromImage: Step 2 - importing disk with config: %v", configParams)

	configPath := fmt.Sprintf("/api2/json/nodes/%s/qemu/%d/config", node, nextID)
	resp, err := c.post(ctx, configPath, configParams)
	if err != nil {
		// If disk import fails, try to clean up the VM
		debugf("CreateVMFromImage: disk import failed, cleaning up VM %d", nextID)
		_ = c.DeleteVM(ctx, node, nextID)
		return 0, "", fmt.Errorf("failed to import disk: %w", err)
	}

	// Set boot order after disk is attached
	bootParams := map[string]any{
		"boot": "order=scsi0",
	}
	_, _ = c.put(ctx, configPath, bootParams)

	// Extract task UPID if present (for async import tracking)
	var result struct {
		Data string `json:"data"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		// Not all operations return a task
		return nextID, "", nil
	}

	return nextID, result.Data, nil
}

// CloneVM clones a template to create a new VM
func (c *Client) CloneVM(ctx context.Context, node string, templateID int, name string, params map[string]any) (int, string, error) {
	nextID, err := c.getNextVMID(ctx)
	if err != nil {
		return 0, "", err
	}

	cloneParams := map[string]any{
		"newid": nextID,
		"name":  name,
		"full":  1,
	}
	maps.Copy(cloneParams, params)

	path := fmt.Sprintf("/api2/json/nodes/%s/qemu/%d/clone", node, templateID)
	resp, err := c.post(ctx, path, cloneParams)
	if err != nil {
		return 0, "", err
	}

	var result struct {
		Data string `json:"data"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nextID, "", nil
	}

	return nextID, result.Data, nil
}

// ConfigureVM updates VM configuration
func (c *Client) ConfigureVM(ctx context.Context, node string, vmid int, params map[string]any) error {
	path := fmt.Sprintf("/api2/json/nodes/%s/qemu/%d/config", node, vmid)
	_, err := c.put(ctx, path, params)
	return err
}

// GetVMConfigRaw returns the full VM config as a generic map without decoding
// typed fields, for callers merging flags into arbitrary disk entries.
func (c *Client) GetVMConfigRaw(ctx context.Context, node string, vmid int) (map[string]any, error) {
	path := fmt.Sprintf("/api2/json/nodes/%s/qemu/%d/config", node, vmid)
	resp, err := c.get(ctx, path)
	if err != nil {
		return nil, err
	}
	var result struct {
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to parse VM config: %w", err)
	}
	return result.Data, nil
}

// SetDiskOptions merges the given key=value options into the existing
// disk config string for `disk` (e.g. "scsi0") on the VM. Preserves the
// volume reference and any existing options not overridden. No-op when
// opts is empty.
func (c *Client) SetDiskOptions(ctx context.Context, node string, vmid int, disk string, opts map[string]string) error {
	if len(opts) == 0 {
		return nil
	}
	cfg, err := c.GetVMConfigRaw(ctx, node, vmid)
	if err != nil {
		return fmt.Errorf("read VM %d config: %w", vmid, err)
	}
	raw, ok := cfg[disk].(string)
	if !ok || raw == "" {
		return fmt.Errorf("disk %q not found in VM %d config", disk, vmid)
	}
	merged := MergeDiskOptions(raw, opts)
	if merged == raw {
		return nil
	}
	return c.ConfigureVM(ctx, node, vmid, map[string]any{disk: merged})
}

// MergeDiskOptions merges `overrides` into an existing Proxmox disk
// config string. The volume reference (first comma-separated token) is
// preserved verbatim; remaining tokens are parsed as k=v pairs and the
// overrides win. Output keys are sorted for stable diffs.
func MergeDiskOptions(existing string, overrides map[string]string) string {
	parts := strings.Split(existing, ",")
	if len(parts) == 0 {
		return existing
	}
	volref := parts[0]
	merged := make(map[string]string, len(parts)+len(overrides))
	for _, p := range parts[1:] {
		kv := strings.SplitN(p, "=", 2)
		if len(kv) == 2 {
			merged[kv[0]] = kv[1]
		}
	}
	maps.Copy(merged, overrides)
	keys := make([]string, 0, len(merged))
	for k := range merged {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]string, 0, len(keys)+1)
	out = append(out, volref)
	for _, k := range keys {
		out = append(out, fmt.Sprintf("%s=%s", k, merged[k]))
	}
	return strings.Join(out, ",")
}

// ResizeVMDisk resizes a VM disk
func (c *Client) ResizeVMDisk(ctx context.Context, node string, vmid int, disk string, size string) error {
	path := fmt.Sprintf("/api2/json/nodes/%s/qemu/%d/resize", node, vmid)
	params := map[string]any{
		"disk": disk,
		"size": size,
	}
	_, err := c.put(ctx, path, params)
	return err
}

// StartVM starts a VM
func (c *Client) StartVM(ctx context.Context, node string, vmid int) (string, error) {
	path := fmt.Sprintf("/api2/json/nodes/%s/qemu/%d/status/start", node, vmid)
	resp, err := c.post(ctx, path, nil)
	if err != nil {
		return "", err
	}

	var result struct {
		Data string `json:"data"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return "", nil
	}

	return result.Data, nil
}

// StopVM stops a VM (hard poweroff — equivalent to pulling the plug).
// Use ShutdownVM for a graceful ACPI shutdown when the guest is
// cooperating.
func (c *Client) StopVM(ctx context.Context, node string, vmid int) (string, error) {
	path := fmt.Sprintf("/api2/json/nodes/%s/qemu/%d/status/stop", node, vmid)
	resp, err := c.post(ctx, path, nil)
	if err != nil {
		return "", err
	}

	var result struct {
		Data string `json:"data"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return "", nil
	}

	return result.Data, nil
}

// ShutdownVM triggers a graceful ACPI shutdown. Returns the task upid;
// the guest may take time to comply. Requires qemu-guest-agent or an
// OS that honors ACPI shutdown signals.
func (c *Client) ShutdownVM(ctx context.Context, node string, vmid int) (string, error) {
	path := fmt.Sprintf("/api2/json/nodes/%s/qemu/%d/status/shutdown", node, vmid)
	resp, err := c.post(ctx, path, nil)
	if err != nil {
		return "", err
	}
	var result struct {
		Data string `json:"data"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return "", nil
	}
	return result.Data, nil
}

// RebootVM triggers a graceful reboot via ACPI. Same guest requirements
// as ShutdownVM.
func (c *Client) RebootVM(ctx context.Context, node string, vmid int) (string, error) {
	path := fmt.Sprintf("/api2/json/nodes/%s/qemu/%d/status/reboot", node, vmid)
	resp, err := c.post(ctx, path, nil)
	if err != nil {
		return "", err
	}
	var result struct {
		Data string `json:"data"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return "", nil
	}
	return result.Data, nil
}

// DeleteVM deletes a VM and waits for the Proxmox destroy task to finish.
// The DELETE endpoint returns immediately with a task UPID while the VM is
// still being torn down; waiting means a caller that recreates a VM of the
// same name right afterward (e.g. a k3s node respec: destroy → recreate)
// doesn't race the async delete and hit "configuration file ... does not
// exist" on the half-removed VM. An empty/unparseable task UPID (nothing to
// wait on) is treated as already complete.
func (c *Client) DeleteVM(ctx context.Context, node string, vmid int) error {
	path := fmt.Sprintf("/api2/json/nodes/%s/qemu/%d", node, vmid)
	resp, err := c.delete(ctx, path)
	if err != nil {
		return err
	}
	var result struct {
		Data string `json:"data"`
	}
	if err := json.Unmarshal(resp, &result); err != nil || result.Data == "" {
		return nil
	}
	if err := c.WaitForTask(ctx, node, result.Data, 2*time.Minute); err != nil {
		return fmt.Errorf("wait for VM %d destroy task: %w", vmid, err)
	}
	return nil
}

// ListTemplates lists all VM templates
func (c *Client) ListTemplates(ctx context.Context) ([]*Template, error) {
	vms, err := c.ListVMs(ctx)
	if err != nil {
		return nil, err
	}

	var templates []*Template
	for _, vm := range vms {
		if vm.Template == 1 {
			templates = append(templates, &Template{
				VMID:   vm.VMID,
				Name:   vm.Name,
				Node:   vm.Node,
				Status: vm.Status,
			})
		}
	}

	return templates, nil
}

// GetTemplate gets a template by name. Returns an error wrapping
// ErrNotFound when Proxmox is reachable but has no template with that name;
// propagates the underlying error verbatim on a transient failure.
func (c *Client) GetTemplate(ctx context.Context, name string) (*Template, error) {
	templates, err := c.ListTemplates(ctx)
	if err != nil {
		return nil, err
	}

	for _, t := range templates {
		if t.Name == name {
			return t, nil
		}
	}

	return nil, fmt.Errorf("template %q: %w", name, ErrNotFound)
}

// StorageContent represents a file in Proxmox storage
type StorageContent struct {
	Volid   string `json:"volid"`
	Format  string `json:"format"`
	Size    int64  `json:"size"`
	Content string `json:"content"`
}

// ListStorageContent lists contents of a storage
func (c *Client) ListStorageContent(ctx context.Context, node, storage, contentType string) ([]*StorageContent, error) {
	path := fmt.Sprintf("/api2/json/nodes/%s/storage/%s/content", node, storage)
	if contentType != "" {
		path += "?content=" + contentType
	}

	resp, err := c.get(ctx, path)
	if err != nil {
		return nil, err
	}

	var result struct {
		Data []*StorageContent `json:"data"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to parse storage content: %w", err)
	}

	return result.Data, nil
}

// StorageInfo represents Proxmox storage configuration
type StorageInfo struct {
	Storage string `json:"storage"`
	Type    string `json:"type"`
	Content string `json:"content"`
	Path    string `json:"path"`
}

// GetStorageInfo gets information about a storage
func (c *Client) GetStorageInfo(ctx context.Context, storage string) (*StorageInfo, error) {
	path := fmt.Sprintf("/api2/json/storage/%s", storage)
	resp, err := c.get(ctx, path)
	if err != nil {
		return nil, err
	}

	var result struct {
		Data StorageInfo `json:"data"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to parse storage info: %w", err)
	}

	return &result.Data, nil
}

// DownloadToStorage starts a storage download, optionally verified by Proxmox.
// It requires a task UPID so callers can check completion before using the file.
func (c *Client) DownloadToStorage(ctx context.Context, node, storage, url, filename, contentType string, checksum ImageChecksum) (string, error) {
	path := fmt.Sprintf("/api2/json/nodes/%s/storage/%s/download-url", node, storage)

	params := map[string]any{
		"url":      url,
		"filename": filename,
		"content":  contentType,
	}
	if checksum.algorithm != "" {
		params["checksum-algorithm"] = checksum.algorithm
		params["checksum"] = checksum.digest
	}

	debugf("DownloadToStorage: downloading %s to %s:%s/%s", url, storage, contentType, filename)

	resp, err := c.post(ctx, path, params)
	if err != nil {
		return "", fmt.Errorf("failed to start download: %w", err)
	}

	var result struct {
		Data string `json:"data"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return "", fmt.Errorf("failed to parse download task: %w", err)
	}
	if result.Data == "" {
		return "", fmt.Errorf("download response did not contain a task UPID")
	}

	return result.Data, nil
}

// ConvertToTemplate converts a VM to a template
func (c *Client) ConvertToTemplate(ctx context.Context, node string, vmid int) error {
	path := fmt.Sprintf("/api2/json/nodes/%s/qemu/%d/template", node, vmid)
	debugf("ConvertToTemplate: converting VM %d to template", vmid)

	_, err := c.post(ctx, path, nil)
	return err
}

// AddCloudInitDrive adds a cloud-init drive to a VM
func (c *Client) AddCloudInitDrive(ctx context.Context, node string, vmid int, storage string) error {
	path := fmt.Sprintf("/api2/json/nodes/%s/qemu/%d/config", node, vmid)

	params := map[string]any{
		"ide2": fmt.Sprintf("%s:cloudinit", storage),
	}

	debugf("AddCloudInitDrive: adding cloud-init drive to VM %d on storage %s", vmid, storage)

	_, err := c.put(ctx, path, params)
	return err
}

// SetCloudInitConfig sets cloud-init configuration for a VM
func (c *Client) SetCloudInitConfig(ctx context.Context, node string, vmid int, config map[string]any) error {
	path := fmt.Sprintf("/api2/json/nodes/%s/qemu/%d/config", node, vmid)

	debugf("SetCloudInitConfig: setting cloud-init config for VM %d: %v", vmid, config)

	_, err := c.put(ctx, path, config)
	return err
}

// RegenerateCloudInit regenerates the cloud-init image
func (c *Client) RegenerateCloudInit(ctx context.Context, node string, vmid int) error {
	path := fmt.Sprintf("/api2/json/nodes/%s/qemu/%d/cloudinit", node, vmid)

	debugf("RegenerateCloudInit: regenerating cloud-init for VM %d", vmid)

	_, err := c.put(ctx, path, nil)
	return err
}

// WaitForTask waits for a task to complete
func (c *Client) WaitForTask(ctx context.Context, node string, upid string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)

	for time.Now().Before(deadline) {
		status, err := c.getTaskStatus(ctx, node, upid)
		if err != nil {
			return err
		}

		if status == "stopped" {
			return nil
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(2 * time.Second):
		}
	}

	return fmt.Errorf("task did not complete within timeout")
}

func (c *Client) getTaskStatus(ctx context.Context, node, upid string) (string, error) {
	path := fmt.Sprintf("/api2/json/nodes/%s/tasks/%s/status", node, url.PathEscape(upid))
	resp, err := c.get(ctx, path)
	if err != nil {
		return "", err
	}

	var result struct {
		Data struct {
			Status     string `json:"status"`
			ExitStatus string `json:"exitstatus"`
		} `json:"data"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return "", err
	}
	if result.Data.Status == "stopped" && result.Data.ExitStatus != "OK" {
		return "", fmt.Errorf("task %s failed: exitstatus %q", upid, result.Data.ExitStatus)
	}

	return result.Data.Status, nil
}

func (c *Client) listNodes(ctx context.Context) ([]string, error) {
	nodes, err := c.ListNodes(ctx)
	if err != nil {
		return nil, err
	}
	names := make([]string, len(nodes))
	for i, n := range nodes {
		names[i] = n.Node
	}
	return names, nil
}

// ListNodeVMs reads one node without coupling known-instance operations to
// inventory availability on unrelated nodes.
func (c *Client) ListNodeVMs(ctx context.Context, node string) ([]*VM, error) {
	path := fmt.Sprintf("/api2/json/nodes/%s/qemu", node)
	resp, err := c.get(ctx, path)
	if err != nil {
		return nil, err
	}

	var result struct {
		Data []*VM `json:"data"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to parse VMs: %w", err)
	}

	for _, vm := range result.Data {
		vm.Node = node
	}
	return result.Data, nil
}

func (c *Client) getNextVMID(ctx context.Context) (int, error) {
	resp, err := c.get(ctx, "/api2/json/cluster/nextid")
	if err != nil {
		return 0, err
	}

	var result struct {
		Data string `json:"data"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return 0, fmt.Errorf("failed to parse next VMID: %w", err)
	}

	var vmid int
	if _, err := fmt.Sscanf(result.Data, "%d", &vmid); err != nil {
		return 0, fmt.Errorf("failed to parse VMID %q: %w", result.Data, err)
	}

	return vmid, nil
}

func (c *Client) get(ctx context.Context, path string) ([]byte, error) {
	return c.doRequest(ctx, "GET", path, nil)
}

func (c *Client) post(ctx context.Context, path string, params map[string]any) ([]byte, error) {
	return c.doRequest(ctx, "POST", path, params)
}

func (c *Client) put(ctx context.Context, path string, params map[string]any) ([]byte, error) {
	return c.doRequest(ctx, "PUT", path, params)
}

func (c *Client) delete(ctx context.Context, path string) ([]byte, error) {
	return c.doRequest(ctx, "DELETE", path, nil)
}

func (c *Client) doRequest(ctx context.Context, method, path string, params map[string]any) ([]byte, error) {
	reqURL := c.endpoint + path
	debugf("HTTP %s %s", method, reqURL)

	var body io.Reader
	if params != nil {
		values := url.Values{}
		for k, v := range params {
			values.Set(k, fmt.Sprintf("%v", v))
		}
		body = bytes.NewBufferString(values.Encode())
	}

	req, err := http.NewRequestWithContext(ctx, method, reqURL, body)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("PVEAPIToken=%s=%s", c.tokenID, c.tokenSecret))
	if params != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		debugf("HTTP request failed: %v", err)
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	debugf("HTTP response status: %d", resp.StatusCode)

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	debugf("HTTP response body: %s", truncate(string(respBody), 500))

	if resp.StatusCode >= 400 {
		return nil, &APIError{StatusCode: resp.StatusCode, Body: string(respBody)}
	}

	return respBody, nil
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

// AgentNetworkInterface represents a network interface from QEMU guest agent
type AgentNetworkInterface struct {
	Name        string           `json:"name"`
	HWAddr      string           `json:"hardware-address"`
	IPAddresses []AgentIPAddress `json:"ip-addresses"`
}

// AgentIPAddress represents an IP address from QEMU guest agent
type AgentIPAddress struct {
	Type    string `json:"ip-address-type"` // ipv4 or ipv6
	Address string `json:"ip-address"`
	Prefix  int    `json:"prefix"`
}

// GetVMIPAddress returns the unique usable IPv4 address on a NIC whose MAC
// matches the authoritative VM config. Missing or ambiguous evidence is an error.
func (c *Client) GetVMIPAddress(ctx context.Context, node string, vmid int, config *VMConfig) (string, error) {
	if config == nil {
		return "", guestIPFailure("vm_nic_unavailable", nil)
	}
	configuredMACs := make(map[[6]byte]struct{})
	for key, value := range config.Raw {
		index, ok := strings.CutPrefix(key, "net")
		if !ok || index == "" {
			continue
		}
		if _, err := strconv.ParseUint(index, 10, 32); err != nil {
			continue
		}
		network, _ := value.(string)
		model, _, _ := strings.Cut(network, ",")
		_, address, _ := strings.Cut(model, "=")
		mac, err := net.ParseMAC(address)
		if err == nil && len(mac) == 6 {
			configuredMACs[[6]byte(mac)] = struct{}{}
		}
	}
	if len(configuredMACs) == 0 {
		return "", guestIPFailure("vm_nic_unavailable", nil)
	}
	path := fmt.Sprintf("/api2/json/nodes/%s/qemu/%d/agent/network-get-interfaces", node, vmid)
	resp, err := c.get(ctx, path)
	if err != nil {
		return "", guestIPFailure("guest_agent_unavailable", err)
	}

	var result struct {
		Data struct {
			Result []AgentNetworkInterface `json:"result"`
		} `json:"data"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return "", guestIPFailure("guest_agent_invalid_response", err)
	}

	var candidate netip.Addr
	for _, iface := range result.Data.Result {
		mac, err := net.ParseMAC(iface.HWAddr)
		if err != nil || len(mac) != 6 {
			continue
		}
		if _, configured := configuredMACs[[6]byte(mac)]; !configured {
			continue
		}
		for _, addr := range iface.IPAddresses {
			if addr.Type != "ipv4" {
				continue
			}
			ip, err := netip.ParseAddr(addr.Address)
			if err != nil || !ip.Is4() || !ip.IsGlobalUnicast() || ip.IsLinkLocalUnicast() {
				continue
			}
			if candidate.IsValid() && candidate != ip {
				return "", guestIPFailure("guest_ip_ambiguous", nil)
			}
			candidate = ip
		}
	}
	if !candidate.IsValid() {
		return "", guestIPFailure("guest_ip_unavailable", nil)
	}
	return candidate.String(), nil
}

// WaitForVMIP waits for a VM to get an IP address
func (c *Client) WaitForVMIP(ctx context.Context, node string, vmid int, timeout time.Duration) (string, error) {
	config, err := c.GetVMConfig(ctx, node, vmid)
	if err != nil {
		return "", fmt.Errorf("read VM config for guest address selection: %w", err)
	}
	deadline := time.Now().Add(timeout)
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		if time.Now().After(deadline) {
			return "", fmt.Errorf("timeout waiting for VM IP")
		}

		ip, err := c.GetVMIPAddress(ctx, node, vmid, config)
		if err == nil && ip != "" {
			return ip, nil
		}

		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-ticker.C:
		}
	}
}

// SnippetExists checks if a snippet file exists in storage
func (c *Client) SnippetExists(ctx context.Context, node, storage, filename string) (bool, error) {
	contents, err := c.ListStorageContent(ctx, node, storage, "snippets")
	if err != nil {
		return false, err
	}

	expectedVolid := fmt.Sprintf("%s:snippets/%s", storage, filename)
	for _, content := range contents {
		if content.Volid == expectedVolid {
			return true, nil
		}
	}

	return false, nil
}

// QemuAgentSnippetName is the standard name for the qemu-agent enablement snippet
const QemuAgentSnippetName = "openctl-qemu-agent.yaml"

// QemuAgentSnippetContent is the cloud-init config that enables qemu-guest-agent
const QemuAgentSnippetContent = `#cloud-config
# This snippet enables qemu-guest-agent for IP detection
# Created by openctl
runcmd:
  - systemctl enable qemu-guest-agent
  - systemctl start qemu-guest-agent
`

// vendorCloudConfig is the subset of cloud-init vendor-data openctl emits: the
// qemu-guest-agent enablement commands (openctl relies on the agent for IP
// discovery) plus optional host packages and first-boot commands. Marshaled
// via yaml so arbitrary runcmd/package strings are escaped correctly rather
// than hand-concatenated.
type vendorCloudConfig struct {
	PackageUpdate bool     `yaml:"package_update,omitempty"`
	Packages      []string `yaml:"packages,omitempty"`
	RunCmd        []string `yaml:"runcmd,omitempty"`
}

// agentRunCmds enables + starts qemu-guest-agent. Prepended to every rendered
// vendor snippet so a VM with custom packages/runcmd keeps IP discovery — the
// same commands the shared QemuAgentSnippetContent carries.
var agentRunCmds = []string{
	"systemctl enable qemu-guest-agent",
	"systemctl start qemu-guest-agent",
}

// RenderVendorData builds a #cloud-config vendor-data snippet enabling
// qemu-guest-agent, installing any requested packages (with a package index
// refresh), and running any first-boot commands after the agent commands.
//
// Emitted as vendor-data (attached via `cicustom vendor=`), which is ADDITIVE
// to Proxmox's generated user-data — so ciuser/cipassword/sshkeys/etc. are
// preserved. A `user=` snippet would REPLACE that generated user-data, which
// is why openctl never uses the user slot here.
func RenderVendorData(packages, runcmd []string) (string, error) {
	cfg := vendorCloudConfig{
		Packages: packages,
		RunCmd:   append(append([]string{}, agentRunCmds...), runcmd...),
	}
	if len(packages) > 0 {
		cfg.PackageUpdate = true
	}
	out, err := yaml.Marshal(cfg)
	if err != nil {
		return "", fmt.Errorf("marshal vendor cloud-config: %w", err)
	}
	return "#cloud-config\n# Created by openctl\n" + string(out), nil
}

// VendorSnippetName is the per-VM vendor snippet filename, keyed by vmid. Per-VM
// (unlike the shared static QemuAgentSnippetName) because the content varies
// with the VM's packages/runcmd.
func VendorSnippetName(vmid int) string {
	return fmt.Sprintf("openctl-vendor-%d.yaml", vmid)
}

// EnsureQemuAgentSnippet ensures the qemu-agent enablement snippet exists
func (c *Client) EnsureQemuAgentSnippet(ctx context.Context, node, storage string) error {
	exists, err := c.SnippetExists(ctx, node, storage, QemuAgentSnippetName)
	if err != nil {
		debugf("EnsureQemuAgentSnippet: failed to check if snippet exists: %v", err)
		// Continue anyway - might work
	}

	if exists {
		debugf("EnsureQemuAgentSnippet: snippet already exists")
		return nil
	}

	debugf("EnsureQemuAgentSnippet: creating snippet")
	return c.UploadSnippet(ctx, node, storage, QemuAgentSnippetName, QemuAgentSnippetContent)
}
