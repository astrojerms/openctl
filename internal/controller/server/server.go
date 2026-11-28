// Package server is the controller's gRPC server. It wires TLS, optional
// auth, the PingService, and reflection (for grpcurl) into a single
// grpc.Server.
package server

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/reflection"

	"github.com/openctl/openctl/internal/controller/auth"
	"github.com/openctl/openctl/internal/controller/blueprints"
	"github.com/openctl/openctl/internal/controller/manifests"
	"github.com/openctl/openctl/internal/controller/operations"
	"github.com/openctl/openctl/internal/controller/overview"
	"github.com/openctl/openctl/internal/controller/providers"
	"github.com/openctl/openctl/internal/templates"
	apiv1 "github.com/openctl/openctl/pkg/api/v1"
)

// ServerVersion is the controller binary version string echoed by Ping.
const ServerVersion = "0.1.0-controller"

// GitCommit is the short git SHA of the build, injected by the Makefile
// via -ldflags at link time. Falls back to "dev" for unlinked-flag
// builds (bare `go build`, tests) so nothing depends on the injection.
var GitCommit = "dev"

// BuildTime is the RFC3339 timestamp of the build, injected the same
// way. "dev" when unset.
var BuildTime = "dev"

// Options configures a Server. Token may be empty to disable auth (used for
// `--no-auth` localhost-only setups). Registry may be nil; the resource
// service still registers but every call will error with "no provider
// registered" until at least one provider is attached.
//
// Operations and Dispatcher together drive Phase 3's async lifecycle: the
// resource service inserts ops into Operations and Notifies the Dispatcher;
// the OperationService exposes the Operations store directly. If both are
// nil, Apply/Delete fall back to the Phase 2 synchronous behavior — useful
// for tests that don't want to spin up the full dispatcher loop.
type Options struct {
	Listen   string
	CertFile string
	KeyFile  string
	Token    string
	// ControllerID is the stable persisted identity used to bind browser reviews.
	ControllerID string
	// Users are named non-root principals authenticated by their own tokens
	// (loaded from the controller's users.yaml). Empty = root-only.
	Users      []auth.User
	Registry   *providers.Registry
	Operations *operations.Store
	Dispatcher *operations.Dispatcher
	// Overview supplies provider-independent persisted inventory and root work.
	Overview *overview.Store
	// BlueprintStore saves reusable definitions and immutable deployment snapshots.
	BlueprintStore *blueprints.Store
	// ProvisioningRoot is the complete config root for managed SSH/trust files.
	ProvisioningRoot string
	// Manifests powers Phase 5 drift detection. Get/List compare observed
	// state against the stored desired manifest. May be nil — drift just
	// won't be populated.
	Manifests *manifests.Store
	// Sessions enables SessionService.Login / browser-shaped auth (UI
	// Phase U1.4). When set, the auth interceptor accepts session tokens
	// alongside the root bearer.
	Sessions *auth.SessionStore
	// GitOpsEnabled reflects running manifest watch/pull automation. Migration
	// requires it disabled to avoid projection changes racing local handoff.
	GitOpsEnabled bool
	ManifestMode  string
	// DiskMirror is the on-disk projection of applied manifests (UI Phase
	// U2.1). When set, the controller surfaces it via RepoService so the
	// UI can show the directory + git status.
	DiskMirror *manifests.DiskMirror
	// Repo wraps DiskMirror.Root() with git operations (UI Phase U2.2).
	// When set, RepoService.Push/Pull/GetStatus are fully functional; when
	// nil, GetStatus still returns the dir but Push/Pull error.
	Repo *manifests.Repo
	// RepoReconcile applies/prunes the source tree after a manual pull.
	RepoReconcile func(context.Context) error
	// Templates is the parameterized-starter registry surfaced via
	// TemplateService. May be nil — the service just returns empty
	// lists in that case.
	Templates *templates.Registry
}

// Server is the controller's gRPC server.
type Server struct {
	opts Options
	grpc *grpc.Server
}

// New constructs a Server. The TLS keypair is loaded eagerly so config
// errors surface here, not on first request.
func New(opts Options) (*Server, error) {
	cert, err := tls.LoadX509KeyPair(opts.CertFile, opts.KeyFile)
	if err != nil {
		return nil, fmt.Errorf("load server keypair: %w", err)
	}
	tlsCfg := &tls.Config{
		Certificates: []tls.Certificate{cert},
		MinVersion:   tls.VersionTLS12,
	}

	srvOpts := []grpc.ServerOption{
		grpc.Creds(credentials.NewTLS(tlsCfg)),
	}
	if opts.Token != "" {
		v := auth.NewValidator(opts.Token)
		if len(opts.Users) > 0 {
			v = v.WithUsers(opts.Users)
		}
		if opts.Sessions != nil {
			v = v.WithSessions(opts.Sessions)
		}
		srvOpts = append(srvOpts,
			grpc.UnaryInterceptor(v.UnaryInterceptor()),
			grpc.StreamInterceptor(v.StreamInterceptor()),
		)
	}

	g := grpc.NewServer(srvOpts...)
	apiv1.RegisterPingServiceServer(g, &pingHandler{
		controllerID:      opts.ControllerID,
		durableOperations: opts.Operations != nil && opts.Dispatcher != nil,
	})
	apiv1.RegisterOverviewServiceServer(g, newOverviewHandler(opts.Overview))
	apiv1.RegisterInventoryServiceServer(g, newInventoryHandler(opts.Manifests))

	registry := opts.Registry
	if registry == nil {
		registry = providers.NewRegistry()
	}
	resourceHandler := newResourceHandler(registry, opts.Operations, opts.Dispatcher, opts.Manifests)
	resourceHandler.mirror = opts.DiskMirror
	resourceHandler.gitopsEnabled = opts.GitOpsEnabled
	resourceHandler.manifestMode = opts.ManifestMode
	if opts.Dispatcher != nil {
		opts.Dispatcher.SetDeleteGuard(resourceHandler.CheckDelete)
	}
	apiv1.RegisterResourceServiceServer(g, resourceHandler)
	if opts.Operations != nil {
		// Guard against a nil *Dispatcher becoming a non-nil interface (which
		// would make CancelOperation attempt to cancel running ops on a nil
		// receiver). Pass a genuine nil interface when there's no dispatcher.
		var canceler runningCanceler
		if opts.Dispatcher != nil {
			canceler = opts.Dispatcher
		}
		apiv1.RegisterOperationServiceServer(g, newOperationHandler(opts.Operations, canceler))
	}
	apiv1.RegisterSchemaServiceServer(g, newSchemaHandler(registry))
	if opts.Sessions != nil {
		apiv1.RegisterSessionServiceServer(g, newSessionHandler(opts.Sessions))
	}
	if opts.DiskMirror != nil {
		repoHandler := newRepoHandler(opts.DiskMirror, opts.Repo)
		repoHandler.mode = opts.ManifestMode
		repoHandler.reconcile = opts.RepoReconcile
		apiv1.RegisterRepoServiceServer(g, repoHandler)
	}
	tmpls := opts.Templates
	if tmpls == nil {
		tmpls = templates.NewRegistry()
	}
	apiv1.RegisterTemplateServiceServer(g, newTemplateHandler(tmpls))
	configHandler := newConfigHandler()
	if opts.ManifestMode != "" {
		configHandler.manifestMode = opts.ManifestMode
	}
	apiv1.RegisterConfigServiceServer(g, configHandler)
	apiv1.RegisterProvisioningServiceServer(g, newProvisioningHandler(registry, opts.ProvisioningRoot))
	apiv1.RegisterBlueprintServiceServer(g, newBlueprintHandler(opts.BlueprintStore, tmpls, resourceHandler, opts.Operations))

	reflection.Register(g)

	return &Server{opts: opts, grpc: g}, nil
}

// Serve listens on the configured address and serves until Stop is called.
func (s *Server) Serve() error {
	ln, err := net.Listen("tcp", s.opts.Listen)
	if err != nil {
		return fmt.Errorf("listen %s: %w", s.opts.Listen, err)
	}
	return s.grpc.Serve(ln)
}

// ServeListener serves on an existing listener. Used by tests that pick an
// ephemeral port and want to know it before the server starts.
func (s *Server) ServeListener(ln net.Listener) error {
	return s.grpc.Serve(ln)
}

// Stop gracefully stops the server, draining in-flight RPCs. Blocks
// until every active RPC (including long-running Watch streams) has
// returned. If clients don't disconnect their streams, this waits
// forever — callers that need a bounded shutdown should use
// StopWithTimeout instead.
func (s *Server) Stop() {
	s.grpc.GracefulStop()
}

// StopWithTimeout is like Stop but caps the graceful drain. If the
// timeout elapses before every stream ends, falls back to grpc.Stop
// (force-close) so shutdown always completes. Suitable for CLI
// `serve` — UI Watch streams stay open indefinitely, so GracefulStop
// on its own would hang forever on Ctrl-C.
func (s *Server) StopWithTimeout(d time.Duration) {
	done := make(chan struct{})
	go func() {
		s.grpc.GracefulStop()
		close(done)
	}()
	select {
	case <-done:
		return
	case <-time.After(d):
		s.grpc.Stop()
		<-done
	}
}

// pingHandler is the trivial implementation of PingService used to verify
// TLS, auth, and the gRPC pipeline end-to-end.
type pingHandler struct {
	apiv1.UnimplementedPingServiceServer
	controllerID      string
	durableOperations bool
}

func (h *pingHandler) Ping(_ context.Context, req *apiv1.PingRequest) (*apiv1.PingResponse, error) {
	return &apiv1.PingResponse{
		Echo:                     req.GetMessage(),
		ServerVersion:            ServerVersion,
		GitCommit:                GitCommit,
		BuildTime:                BuildTime,
		ControllerId:             h.controllerID,
		SupportsIdempotentApply:  h.durableOperations,
		SupportsIdempotentDelete: h.durableOperations,
	}, nil
}
