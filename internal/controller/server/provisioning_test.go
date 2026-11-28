package server

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"

	"github.com/openctl/openctl/internal/controller/auth"
	"github.com/openctl/openctl/internal/controller/providers"
	apiv1 "github.com/openctl/openctl/pkg/api/v1"
)

type provisioningProvider struct {
	fakeProvider
	placementErr, trustErr          error
	placementContext, placementNode string
}

func (*provisioningProvider) Name() string { return "proxmox" }
func (p *provisioningProvider) Placement(_ context.Context, c, n string) (*providers.Placement, error) {
	p.placementContext = c
	p.placementNode = n
	return &providers.Placement{Context: c, Node: n}, p.placementErr
}
func (p *provisioningProvider) InspectGuestSSH(context.Context, string) (*providers.GuestSSHTrust, error) {
	return &providers.GuestSSHTrust{VMIdentity: "immutable", IP: "192.0.2.1", KeyFingerprint: "SHA256:fixture", KnownHosts: "fixture\n"}, p.trustErr
}
func TestProvisioningMutationsRequireAdminAndNeverTouchFilesOnDenial(t *testing.T) {
	root := filepath.Join(t.TempDir(), "unused")
	h := newProvisioningHandler(nil, root)
	calls := []func(context.Context) error{
		func(ctx context.Context) error {
			_, err := h.SaveProxmoxContext(ctx, &apiv1.SaveProxmoxContextRequest{})
			return err
		},
		func(ctx context.Context) error {
			_, err := h.CreateSSHIdentity(ctx, &apiv1.CreateSSHIdentityRequest{Name: "key"})
			return err
		},
		func(ctx context.Context) error {
			_, err := h.CreateSSHAccess(ctx, &apiv1.CreateSSHAccessRequest{IdentityName: "key", VmName: "guest"})
			return err
		},
		func(ctx context.Context) error {
			_, err := h.ReviewSSHAccess(ctx, &apiv1.ReviewSSHAccessRequest{Id: "id"})
			return err
		},
		func(ctx context.Context) error {
			_, err := h.VerifySSHAccess(ctx, &apiv1.VerifySSHAccessRequest{Id: "id"})
			return err
		},
	}
	for _, role := range []auth.Role{auth.RoleViewer, auth.RoleEditor} {
		for _, call := range calls {
			if err := call(ctxWithRole(role)); status.Code(err) != codes.PermissionDenied {
				t.Fatal("non-admin mutation allowed", err)
			}
		}
	}
	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Fatal("denied request created provisioning data", err)
	}
}
func TestMissingProvisioningRootFailsClosedWithoutHOMEFallback(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	h := newProvisioningHandler(nil, "")
	ctx := ctxWithRole(auth.RoleAdmin)
	if _, err := h.CreateSSHIdentity(ctx, &apiv1.CreateSSHIdentityRequest{Name: "key"}); status.Code(err) != codes.Unavailable {
		t.Fatal("empty root accepted", err)
	}
	if _, err := h.ListProxmoxContexts(ctx, &apiv1.ListProxmoxContextsRequest{}); status.Code(err) != codes.Unavailable {
		t.Fatal("empty root read accepted", err)
	}
	if entries, err := os.ReadDir(home); err != nil || len(entries) != 0 {
		t.Fatal("empty root touched HOME", err)
	}
}
func TestSavedNamedContextsAreSanitizedAndRequireRestart(t *testing.T) {
	root := t.TempDir()
	if err := os.Chmod(root, 0700); err != nil {
		t.Fatal(err)
	}
	h := newProvisioningHandler(nil, root)
	ctx := ctxWithRole(auth.RoleAdmin)
	for _, name := range []string{"one", "two"} {
		response, err := h.SaveProxmoxContext(ctx, &apiv1.SaveProxmoxContextRequest{Name: name, Endpoint: "https://pve.example.test", TokenId: "fixture", TokenSecret: "PRIVATE-CREDENTIAL", SetDefault: name == "one"})
		if err != nil || !response.RestartRequired {
			t.Fatal("save context", err)
		}
	}
	response, err := h.ListProxmoxContexts(ctx, &apiv1.ListProxmoxContextsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if len(response.Contexts) != 2 || len(response.ActiveContexts) != 0 || !response.RestartRequired {
		t.Fatal("saved contexts misreported as active")
	}
	data, err := protojson.Marshal(response)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "PRIVATE-CREDENTIAL") {
		t.Fatal("secret returned")
	}
	if !response.Contexts[0].HasSecret {
		t.Fatal("credential presence missing")
	}
}
func TestPlacementUsesExplicitSelectedActiveContextAndSanitizesFailure(t *testing.T) {
	p := &provisioningProvider{}
	registry := providers.NewRegistry()
	registry.Register(p)
	h := newProvisioningHandler(registry, "")
	ctx := ctxWithRole(auth.RoleViewer)
	if _, err := h.GetProxmoxPlacement(ctx, &apiv1.GetProxmoxPlacementRequest{}); status.Code(err) != codes.InvalidArgument {
		t.Fatal("implicit default placement accepted", err)
	}
	if _, err := h.GetProxmoxPlacement(ctx, &apiv1.GetProxmoxPlacementRequest{Context: "selected", Node: "node-a"}); err != nil {
		t.Fatal(err)
	}
	if p.placementContext != "selected" || p.placementNode != "node-a" {
		t.Fatal("placement queried another context or node")
	}
	p.placementErr = fmt.Errorf("https://SECRET@example.invalid provider response")
	if out, err := h.GetProxmoxPlacement(ctx, &apiv1.GetProxmoxPlacementRequest{Context: "selected", Node: "node-b"}); out != nil || status.Code(err) != codes.Unavailable || strings.Contains(err.Error(), "SECRET") {
		t.Fatal("unsafe or invented placement response", err)
	}
}
