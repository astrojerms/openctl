package providers

import (
	"context"

	"github.com/openctl/openctl/pkg/protocol"
)

// Discoverer exposes read-only inventory without admitting resources to management.
type Discoverer interface {
	DiscoveryContexts() []DiscoveryContext
	Discover(ctx context.Context, contextName string) ([]DiscoveredResource, error)
	TestConnection(ctx context.Context, contextName string) error
}

type DiscoveryContext struct {
	Name     string
	Endpoint string
	Default  bool
}

type DiscoveredResource struct {
	Context          string
	Node             string
	VMID             int
	Identity         string
	Resource         *protocol.Resource
	Managed          bool
	Adoptable        bool
	Reason           string
	IdentityRecorded bool
}

// IdentityManager records or releases management bindings without provider writes.
// Adoption verifies identity before calling this; forgetting releases only tracking.
type IdentityManager interface {
	ObserveIdentity(ctx context.Context, manifest *protocol.Resource, identity string) (*protocol.Resource, error)
	BindIdentity(ctx context.Context, manifest *protocol.Resource, identity string) error
	ReleaseIdentity(ctx context.Context, name string) error
	ConfirmIdentity(ctx context.Context, manifest *protocol.Resource, identity string) error
}

// ProvisioningInspector exposes selected-context placement and fenced guest trust.
type ProvisioningInspector interface {
	Placement(ctx context.Context, contextName, node string) (*Placement, error)
	InspectGuestSSH(ctx context.Context, name string) (*GuestSSHTrust, error)
}

type Placement struct {
	Context     string
	Node        string
	Nodes       []PlacementNode
	Templates   []PlacementTemplate
	Storages    []PlacementStorage
	Bridges     []PlacementBridge
	Diagnostics []BootstrapDiagnostic
}

type PlacementNode struct {
	Name                          string
	MaxCPU, MaxMemory, FreeMemory int64
}
type PlacementDisk struct{ Device, Volume, Size string }
type PlacementTemplate struct {
	VMID  int64
	Name  string
	Disks []PlacementDisk
}
type PlacementStorage struct {
	Name, Type       string
	Total, Available int64
}
type PlacementBridge struct {
	Name    string
	Active  bool
	Address string
}
type BootstrapDiagnostic struct {
	Code       string
	Configured bool
	Message    string
	Blocking   bool
}
type GuestSSHTrust struct{ VMIdentity, IP, KeyFingerprint, KnownHosts string }
