package server

import (
	"context"
	"errors"
	"net/url"
	"path/filepath"
	"sort"
	"sync"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/openctl/openctl/internal/config"
	"github.com/openctl/openctl/internal/controller/auth"
	"github.com/openctl/openctl/internal/controller/providers"
	"github.com/openctl/openctl/internal/controller/provisioning"
	apiv1 "github.com/openctl/openctl/pkg/api/v1"
)

type provisioningHandler struct {
	apiv1.UnimplementedProvisioningServiceServer
	registry        *providers.Registry
	root            string
	store           *provisioning.Store
	mu              sync.Mutex
	initialDigest   [32]byte
	initialReadable bool
}

func newProvisioningHandler(registry *providers.Registry, root string) *provisioningHandler {
	h := &provisioningHandler{registry: registry, root: root, store: provisioning.NewStore(root)}
	if h.rootAvailable() == nil {
		if d, err := provisioning.ReadConfig(root); err == nil {
			h.initialDigest = d.Digest()
			h.initialReadable = true
		}
	}
	return h
}
func (h *provisioningHandler) rootAvailable() error {
	if !filepath.IsAbs(h.root) || filepath.Clean(h.root) == string(filepath.Separator) {
		return status.Error(codes.Unavailable, "controller provisioning root is not configured")
	}
	return nil
}
func provisioningError(err error) error {
	switch {
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return status.FromContextError(err).Err()
	case errors.Is(err, provisioning.ErrInvalid):
		return status.Error(codes.InvalidArgument, "invalid provisioning input; check names, verified public trust material and controller-local files")
	case errors.Is(err, provisioning.ErrConflict):
		return status.Error(codes.AlreadyExists, "managed name, exclusive trust file or immutable trust binding conflicts; inspect the existing intent rather than overwriting it")
	case errors.Is(err, provisioning.ErrNotFound):
		return status.Error(codes.NotFound, "managed identity or access intent not found")
	default:
		return status.Error(codes.FailedPrecondition, "provisioning data is unavailable; inspect controller-local configuration, permissions and trust prerequisites")
	}
}
func (h *provisioningHandler) inspector() (providers.ProvisioningInspector, error) {
	if h.registry == nil {
		return nil, status.Error(codes.Unavailable, "active Proxmox configuration is unavailable; saved configuration requires a controller restart")
	}
	p, err := h.registry.For("proxmox.openctl.io/v1")
	if err != nil {
		return nil, status.Error(codes.Unavailable, "active Proxmox configuration is unavailable; saved configuration requires a controller restart")
	}
	inspector, ok := p.(providers.ProvisioningInspector)
	if !ok {
		return nil, status.Error(codes.Unavailable, "active provider does not support native placement and QGA trust inspection")
	}
	return inspector, nil
}
func provisioningEndpoint(raw string) string {
	endpoint, err := url.Parse(raw)
	if err != nil || endpoint.Scheme != "https" || endpoint.Hostname() == "" {
		return ""
	}
	endpoint.User = nil
	endpoint.RawQuery = ""
	endpoint.Fragment = ""
	return endpoint.String()
}
func contextConfig(name string, p *config.Provider) *apiv1.ProxmoxContextConfig {
	c := p.Contexts[name]
	if c == nil {
		return nil
	}
	out := &apiv1.ProxmoxContextConfig{Name: name, Endpoint: provisioningEndpoint(c.Endpoint), Node: c.Node, CaFile: c.CAFile, InsecureSkipVerify: c.InsecureSkipVerify, DefaultContext: p.DefaultContext == name}
	if cred := p.Credentials[c.Credentials]; cred != nil {
		out.TokenId = cred.TokenID
		out.HasSecret = cred.TokenSecret != "" || cred.TokenSecretFile != ""
		out.TokenSecretFile = cred.TokenSecretFile
	}
	if s := c.SnippetSSH; s != nil {
		out.SnippetSsh = &apiv1.ProvisioningSnippetSSH{Hosts: s.Hosts, User: s.User, IdentityFile: s.IdentityFile, KnownHostsFile: s.KnownHostsFile}
	}
	return out
}
func (h *provisioningHandler) ListProxmoxContexts(ctx context.Context, _ *apiv1.ListProxmoxContextsRequest) (*apiv1.ListProxmoxContextsResponse, error) {
	if err := authorize(ctx, auth.RoleViewer); err != nil {
		return nil, err
	}
	if err := h.rootAvailable(); err != nil {
		return nil, err
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	doc, err := provisioning.ReadConfig(h.root)
	if err != nil {
		return nil, provisioningError(err)
	}
	out := &apiv1.ListProxmoxContextsResponse{RestartRequired: !h.initialReadable || doc.Digest() != h.initialDigest, Message: "Saved configuration is separate from active provider authority. Edits require an explicit controller restart; no hot reload or restart action is provided."}
	if p := doc.Config().Providers["proxmox"]; p != nil {
		names := make([]string, 0, len(p.Contexts))
		for name := range p.Contexts {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			if c := contextConfig(name, p); c != nil {
				out.Contexts = append(out.Contexts, c)
			}
		}
	}
	if h.registry != nil {
		if p, err := h.registry.For("proxmox.openctl.io/v1"); err == nil {
			if d, ok := p.(providers.Discoverer); ok {
				for _, c := range d.DiscoveryContexts() {
					out.ActiveContexts = append(out.ActiveContexts, &apiv1.ActiveProxmoxContext{Name: c.Name, Endpoint: provisioningEndpoint(c.Endpoint), DefaultContext: c.Default})
				}
			}
		}
	}
	// A saved endpoint without a matching active client is never presented as active.
	active := map[string]string{}
	for _, c := range out.ActiveContexts {
		active[c.Name] = c.Endpoint
	}
	for _, c := range out.Contexts {
		if endpoint, ok := active[c.Name]; !ok || endpoint != c.Endpoint {
			out.RestartRequired = true
		}
	}
	return out, nil
}
func (h *provisioningHandler) SaveProxmoxContext(ctx context.Context, req *apiv1.SaveProxmoxContextRequest) (*apiv1.SaveProxmoxContextResponse, error) {
	if err := authorize(ctx, auth.RoleAdmin); err != nil {
		return nil, err
	}
	if err := h.rootAvailable(); err != nil {
		return nil, err
	}
	configWriteMu.Lock()
	defer configWriteMu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, status.FromContextError(err).Err()
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	doc, err := provisioning.ReadConfig(h.root)
	if err != nil {
		return nil, provisioningError(err)
	}
	in := provisioning.ContextInput{Name: req.GetName(), Endpoint: req.GetEndpoint(), Node: req.GetNode(), TokenID: req.GetTokenId(), TokenSecret: req.GetTokenSecret(), TokenSecretFile: req.GetTokenSecretFile(), CAFile: req.GetCaFile(), CAPEM: req.GetCaPem(), KnownHosts: req.GetKnownHosts(), SetDefault: req.GetSetDefault()}
	if s := req.GetSnippetSsh(); s != nil {
		in.SnippetSSH = &provisioning.SnippetSSH{Hosts: s.GetHosts(), User: s.GetUser(), IdentityFile: s.GetIdentityFile(), KnownHostsFile: s.GetKnownHostsFile()}
	}
	if err := doc.SaveContext(h.root, in); err != nil {
		return nil, provisioningError(err)
	}
	saved, err := provisioning.ReadConfig(h.root)
	if err != nil {
		return nil, provisioningError(err)
	}
	return &apiv1.SaveProxmoxContextResponse{Context: contextConfig(req.GetName(), saved.Config().Providers["proxmox"]), RestartRequired: true, Message: "Saved only. Active credentials and trust are unchanged until the operator explicitly restarts the controller."}, nil
}
func (h *provisioningHandler) GetProxmoxPlacement(ctx context.Context, req *apiv1.GetProxmoxPlacementRequest) (*apiv1.GetProxmoxPlacementResponse, error) {
	if err := authorize(ctx, auth.RoleViewer); err != nil {
		return nil, err
	}
	if req.GetContext() == "" {
		return nil, status.Error(codes.InvalidArgument, "select an explicit active Proxmox context")
	}
	inspector, err := h.inspector()
	if err != nil {
		return nil, err
	}
	p, err := inspector.Placement(ctx, req.GetContext(), req.GetNode())
	if err != nil || p == nil {
		return nil, status.Error(codes.Unavailable, "selected active Proxmox context or node placement is unavailable; verify HTTPS trust, connectivity and read permissions")
	}
	out := &apiv1.GetProxmoxPlacementResponse{Context: p.Context, Node: p.Node}
	for _, n := range p.Nodes {
		out.Nodes = append(out.Nodes, &apiv1.PlacementNode{Name: n.Name, MaxCpu: n.MaxCPU, MaxMemory: n.MaxMemory, FreeMemory: n.FreeMemory})
	}
	for _, t := range p.Templates {
		item := &apiv1.PlacementTemplate{Vmid: t.VMID, Name: t.Name}
		for _, d := range t.Disks {
			item.Disks = append(item.Disks, &apiv1.PlacementDisk{Device: d.Device, Volume: d.Volume, Size: d.Size})
		}
		out.Templates = append(out.Templates, item)
	}
	for _, s := range p.Storages {
		out.Storages = append(out.Storages, &apiv1.PlacementStorage{Name: s.Name, Type: s.Type, Total: s.Total, Available: s.Available})
	}
	for _, b := range p.Bridges {
		out.Bridges = append(out.Bridges, &apiv1.PlacementBridge{Name: b.Name, Active: b.Active, Address: b.Address})
	}
	for _, d := range p.Diagnostics {
		out.Diagnostics = append(out.Diagnostics, &apiv1.BootstrapDiagnostic{Code: d.Code, Configured: d.Configured, Message: d.Message, Blocking: d.Blocking})
	}
	return out, nil
}
func identityProto(i *provisioning.Identity) *apiv1.SSHIdentity {
	return &apiv1.SSHIdentity{Name: i.Name, PublicKey: i.PublicKey, PrivateKeyFile: i.PrivateKeyFile}
}
func accessProto(a *provisioning.Access) *apiv1.SSHAccess {
	return &apiv1.SSHAccess{Id: a.ID, VmName: a.VMName, IdentityName: a.IdentityName, PublicKey: a.PublicKey, PrivateKeyFile: a.PrivateKeyFile, KnownHostsFile: a.KnownHostsFile, State: a.State, VmIdentity: a.VMIdentity, Ip: a.IP, KeyFingerprint: a.KeyFingerprint}
}
func (h *provisioningHandler) ListSSHIdentities(ctx context.Context, _ *apiv1.ListSSHIdentitiesRequest) (*apiv1.ListSSHIdentitiesResponse, error) {
	if err := authorize(ctx, auth.RoleViewer); err != nil {
		return nil, err
	}
	if err := h.rootAvailable(); err != nil {
		return nil, err
	}
	items, err := h.store.ListIdentities()
	if err != nil {
		return nil, provisioningError(err)
	}
	out := &apiv1.ListSSHIdentitiesResponse{}
	for _, i := range items {
		out.Identities = append(out.Identities, identityProto(i))
	}
	return out, nil
}
func (h *provisioningHandler) CreateSSHIdentity(ctx context.Context, req *apiv1.CreateSSHIdentityRequest) (*apiv1.CreateSSHIdentityResponse, error) {
	if err := authorize(ctx, auth.RoleAdmin); err != nil {
		return nil, err
	}
	if err := h.rootAvailable(); err != nil {
		return nil, err
	}
	i, err := h.store.CreateIdentity(ctx, req.GetName())
	if err != nil {
		return nil, provisioningError(err)
	}
	return &apiv1.CreateSSHIdentityResponse{Identity: identityProto(i)}, nil
}
func (h *provisioningHandler) ListSSHAccess(ctx context.Context, req *apiv1.ListSSHAccessRequest) (*apiv1.ListSSHAccessResponse, error) {
	if err := authorize(ctx, auth.RoleViewer); err != nil {
		return nil, err
	}
	if err := h.rootAvailable(); err != nil {
		return nil, err
	}
	items, err := h.store.ListAccess(req.GetVmName())
	if err != nil {
		return nil, provisioningError(err)
	}
	out := &apiv1.ListSSHAccessResponse{}
	for _, a := range items {
		out.Access = append(out.Access, accessProto(a))
	}
	return out, nil
}
func (h *provisioningHandler) CreateSSHAccess(ctx context.Context, req *apiv1.CreateSSHAccessRequest) (*apiv1.CreateSSHAccessResponse, error) {
	if err := authorize(ctx, auth.RoleAdmin); err != nil {
		return nil, err
	}
	if err := h.rootAvailable(); err != nil {
		return nil, err
	}
	a, err := h.store.CreateAccess(ctx, req.GetIdentityName(), req.GetVmName())
	if err != nil {
		return nil, provisioningError(err)
	}
	return &apiv1.CreateSSHAccessResponse{Access: accessProto(a)}, nil
}
func (h *provisioningHandler) ReviewSSHAccess(ctx context.Context, req *apiv1.ReviewSSHAccessRequest) (*apiv1.ReviewSSHAccessResponse, error) {
	if err := authorize(ctx, auth.RoleAdmin); err != nil {
		return nil, err
	}
	if err := h.rootAvailable(); err != nil {
		return nil, err
	}
	inspector, err := h.inspector()
	if err != nil {
		return nil, err
	}
	a, trust, err := h.store.Review(ctx, req.GetId(), func(name string) (*provisioning.Trust, error) {
		inspected, err := inspector.InspectGuestSSH(ctx, name)
		if err != nil || inspected == nil {
			return nil, status.Error(codes.Unavailable, "cannot inspect the managed VM identity, configured-MAC guest IP and QGA SSH host key over verified Proxmox HTTPS")
		}
		return &provisioning.Trust{VMIdentity: inspected.VMIdentity, IP: inspected.IP, KeyFingerprint: inspected.KeyFingerprint, KnownHosts: inspected.KnownHosts}, nil
	})
	if err != nil {
		return nil, provisioningError(err)
	}
	return &apiv1.ReviewSSHAccessResponse{Access: accessProto(a), VmIdentity: trust.VMIdentity, Ip: trust.IP, KeyFingerprint: trust.KeyFingerprint}, nil
}
func (h *provisioningHandler) VerifySSHAccess(ctx context.Context, req *apiv1.VerifySSHAccessRequest) (*apiv1.VerifySSHAccessResponse, error) {
	if err := authorize(ctx, auth.RoleAdmin); err != nil {
		return nil, err
	}
	if err := h.rootAvailable(); err != nil {
		return nil, err
	}
	inspector, err := h.inspector()
	if err != nil {
		return nil, err
	}
	a, err := h.store.Verify(ctx, req.GetId(), req.GetExpectedVmIdentity(), req.GetExpectedIp(), req.GetExpectedKeyFingerprint(), func(name string) (*provisioning.Trust, error) {
		trust, err := inspector.InspectGuestSSH(ctx, name)
		if err != nil || trust == nil {
			return nil, status.Error(codes.Unavailable, "fresh QGA trust inspection is unavailable; no host key was accepted")
		}
		return &provisioning.Trust{VMIdentity: trust.VMIdentity, IP: trust.IP, KeyFingerprint: trust.KeyFingerprint, KnownHosts: trust.KnownHosts}, nil
	})
	if err != nil {
		return nil, provisioningError(err)
	}
	return &apiv1.VerifySSHAccessResponse{Access: accessProto(a)}, nil
}
