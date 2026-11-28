package proxmox

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/openctl/openctl/internal/controller/providers"
	pmclient "github.com/openctl/openctl/pkg/proxmox/client"
)

var _ providers.ProvisioningInspector = (*Provider)(nil)

// Placement observes only the selected active context and, when supplied, node.
func (p *Provider) Placement(ctx context.Context, contextName, node string) (*providers.Placement, error) {
	h, resolved, err := p.handlerForContext(contextName)
	if err != nil {
		return nil, fmt.Errorf("placement unavailable: selected context is not active")
	}
	cfg := h.Config()
	if cfg.InsecureSkipVerify || !strings.HasPrefix(cfg.Endpoint, "https://") {
		return nil, fmt.Errorf("placement requires certificate-verified Proxmox HTTPS")
	}
	unavailable := func() (*providers.Placement, error) {
		if ctx.Err() != nil {
			return nil, fmt.Errorf("placement unavailable: %w", ctx.Err())
		}
		return nil, fmt.Errorf("placement unavailable: cannot read selected node inventory; check connectivity and Proxmox audit permissions")
	}
	c := h.Client()
	out := &providers.Placement{Context: resolved, Node: node}
	if node == "" {
		nodes, err := c.ListNodes(ctx)
		if err != nil {
			return unavailable()
		}
		for _, n := range nodes {
			if n.Status == "online" {
				out.Nodes = append(out.Nodes, providers.PlacementNode{Name: n.Node, MaxCPU: int64(n.MaxCPU), MaxMemory: n.MaxMem, FreeMemory: n.MaxMem - n.Mem})
			}
		}
		sort.Slice(out.Nodes, func(i, j int) bool { return out.Nodes[i].Name < out.Nodes[j].Name })
		return out, nil
	}
	// Node names become API path components, never arbitrary paths or queries.
	if !validPlacementNode(node) {
		return nil, fmt.Errorf("placement unavailable: invalid node")
	}
	vms, err := c.ListNodeVMs(ctx, node)
	if err != nil {
		return unavailable()
	}
	for _, vm := range vms {
		if vm.Template == 0 {
			continue
		}
		raw, err := c.GetVMConfigRaw(ctx, node, vm.VMID)
		if err != nil {
			return unavailable()
		}
		out.Templates = append(out.Templates, providers.PlacementTemplate{VMID: int64(vm.VMID), Name: vm.Name, Disks: placementDisks(raw)})
	}
	storages, err := c.ListNodeStorages(ctx, node)
	if err != nil {
		return unavailable()
	}
	for _, s := range storages {
		if contentIncludes(s.Content, "images") {
			out.Storages = append(out.Storages, providers.PlacementStorage{Name: s.Storage, Type: s.Type, Total: s.Total, Available: s.Available})
		}
	}
	bridges, err := c.ListNodeBridges(ctx, node)
	if err != nil {
		return unavailable()
	}
	for _, b := range bridges {
		out.Bridges = append(out.Bridges, providers.PlacementBridge{Name: b.Iface, Active: b.Active != 0, Address: b.Address})
	}
	_, snippets := pmclient.PickSnippetsStorage(storages, "")
	out.Diagnostics = append(out.Diagnostics, providers.BootstrapDiagnostic{Code: "snippet-storage", Configured: snippets, Blocking: true, Message: "Cloud-init bootstrap requires active snippets-capable storage on this node."})
	ssh := cfg.SnippetSSH
	host, identity, trust := false, false, false
	if ssh != nil {
		host = ssh.Hosts[node] != ""
		identity = ssh.IdentityFile != ""
		trust = ssh.KnownHostsFile != ""
	}
	out.Diagnostics = append(out.Diagnostics,
		providers.BootstrapDiagnostic{Code: "snippet-ssh-host", Configured: host, Blocking: true, Message: "Snippet uploads require an explicit SSH host mapping for this node."},
		providers.BootstrapDiagnostic{Code: "snippet-ssh-identity", Configured: identity, Message: "Authorize the controller public key on the node out of band; an omitted identity uses controller OpenSSH defaults."},
		providers.BootstrapDiagnostic{Code: "snippet-ssh-known-hosts", Configured: trust, Message: "Independently verify node SSH host keys; an omitted file uses controller OpenSSH defaults. Configuration is not a connectivity or authorization check."})
	sort.Slice(out.Templates, func(i, j int) bool { return out.Templates[i].VMID < out.Templates[j].VMID })
	sort.Slice(out.Storages, func(i, j int) bool { return out.Storages[i].Name < out.Storages[j].Name })
	sort.Slice(out.Bridges, func(i, j int) bool { return out.Bridges[i].Name < out.Bridges[j].Name })
	return out, nil
}

func validPlacementNode(node string) bool {
	if node == "" {
		return false
	}
	for _, r := range node {
		allowed := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' || r == '.'
		if !allowed {
			return false
		}
	}
	return node != "." && node != ".."
}

func contentIncludes(content, wanted string) bool {
	for part := range strings.SplitSeq(content, ",") {
		if strings.TrimSpace(part) == wanted {
			return true
		}
	}
	return false
}

func placementDisks(raw map[string]any) []providers.PlacementDisk {
	var disks []providers.PlacementDisk
	for device, value := range raw {
		prefix := ""
		for _, p := range []string{"scsi", "sata", "virtio", "ide"} {
			if strings.HasPrefix(device, p) {
				prefix = p
				break
			}
		}
		if prefix == "" || len(device) == len(prefix) {
			continue
		}
		valid := true
		for _, r := range device[len(prefix):] {
			if r < '0' || r > '9' {
				valid = false
				break
			}
		}
		if !valid {
			continue
		}
		text, ok := value.(string)
		if !ok || text == "" {
			continue
		}
		parts := strings.Split(text, ",")
		if parts[0] == "none" || contentIncludes(text, "media=cdrom") {
			continue
		}
		disk := providers.PlacementDisk{Device: device, Volume: parts[0]}
		for _, part := range parts[1:] {
			if size, ok := strings.CutPrefix(part, "size="); ok {
				disk.Size = size
			}
		}
		disks = append(disks, disk)
	}
	sort.Slice(disks, func(i, j int) bool { return disks[i].Device < disks[j].Device })
	return disks
}
