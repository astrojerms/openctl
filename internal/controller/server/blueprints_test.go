package server

import (
	"context"
	"encoding/json"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/structpb"

	"github.com/openctl/openctl/internal/controller/auth"
	"github.com/openctl/openctl/internal/controller/blueprints"
	"github.com/openctl/openctl/internal/controller/operations"
	"github.com/openctl/openctl/internal/controller/providers"
	"github.com/openctl/openctl/internal/templates"
	apiv1 "github.com/openctl/openctl/pkg/api/v1"
)

func blueprintDefinition(t *testing.T) *structpb.Struct {
	t.Helper()
	var document map[string]any
	if err := json.Unmarshal([]byte(`{"parameters":[{"name":"name","type":"string","required":true}],"steps":[{"id":"first","title":"First","resource":{"apiVersion":"fake.openctl.io/v1","kind":"FakeKind","metadata":{"name":{"$param":"name"},"annotations":{"note":"preserve"}},"spec":{"size":1}}},{"id":"second","resource":{"apiVersion":"fake.openctl.io/v1","kind":"FakeKind","metadata":{"name":"second-target"},"spec":{}}}]}`), &document); err != nil {
		t.Fatal(err)
	}
	pb, err := structpb.NewStruct(document)
	if err != nil {
		t.Fatal(err)
	}
	return pb
}
func createBlueprintInstance(t *testing.T, h *blueprintHandler, ctx context.Context) *apiv1.Deployment {
	t.Helper()
	b, err := h.CreateBlueprint(ctx, &apiv1.CreateBlueprintRequest{Name: "reusable", Definition: blueprintDefinition(t)})
	if err != nil {
		t.Fatal(err)
	}
	params, err := structpb.NewStruct(map[string]any{"name": "target"})
	if err != nil {
		t.Fatal(err)
	}
	d, err := h.CreateDeployment(ctx, &apiv1.CreateDeploymentRequest{Name: "instance", BlueprintName: b.Name, ExpectedBlueprintRevision: b.Revision, Parameters: params})
	if err != nil {
		t.Fatal(err)
	}
	return d
}
func TestBlueprintCreationAndGroupedRecoveryNeverScanOrSubmit(t *testing.T) {
	provider := &fakeProvider{}
	resources, ops, db := requestHandlers(t, provider, 0)
	h := newBlueprintHandler(blueprints.New(db), templates.Default(), resources, ops.store)
	ctx := context.Background()
	d := createBlueprintInstance(t, h, ctx)
	if len(d.Steps) != 2 || len(d.Steps[0].Attempts) != 0 || d.Steps[0].Resource.Metadata.Annotations["note"] != "preserve" {
		t.Fatal("invalid snapshot")
	}
	if _, err := h.GetDeployment(ctx, &apiv1.GetDeploymentRequest{Name: d.Name}); err != nil {
		t.Fatal(err)
	}
	if _, err := h.ListDeployments(ctx, &apiv1.ListDeploymentsRequest{}); err != nil {
		t.Fatal(err)
	}
	if len(provider.gets) != 0 || len(provider.lists) != 0 || len(provider.applied) != 0 || len(provider.deletes) != 0 {
		t.Fatal("saved status contacted provider")
	}
	var count int
	if err := db.QueryRow(`SELECT count(*) FROM operations`).Scan(&count); err != nil || count != 0 {
		t.Fatal("instance creation/reload submitted work")
	}
	if _, err := h.PreviewDeploymentStep(ctx, &apiv1.PreviewDeploymentStepRequest{Name: d.Name, Id: "first"}); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT count(*) FROM operations`).Scan(&count); err != nil || count != 0 {
		t.Fatal("preview admitted work")
	}
}
func TestDeploymentLostAcknowledgementRecoversExactNativeRequest(t *testing.T) {
	provider := &fakeProvider{}
	resources, ops, db := requestHandlers(t, provider, 0)
	store := blueprints.New(db)
	h := newBlueprintHandler(store, templates.Default(), resources, ops.store)
	ctx := auth.ContextWithPrincipal(context.Background(), auth.Principal{UserID: "alice", Role: auth.RoleEditor})
	d := createBlueprintInstance(t, h, ctx)
	request := &apiv1.ApplyDeploymentStepRequest{Name: d.Name, Id: "first", ExpectedIntentRevision: d.Steps[0].IntentRevision, RequestId: "lost-ack", AllowDestructive: true, IKnowThisBreaksTheCluster: true}
	first, err := h.ApplyDeploymentStep(ctx, request)
	if err != nil {
		t.Fatal(err)
	}
	// Forget the HTTP response and reconstruct the service over durable stores.
	reopened := newBlueprintHandler(blueprints.New(db), templates.Default(), resources, ops.store)
	gets := len(provider.gets)
	recovered, err := reopened.GetDeployment(ctx, &apiv1.GetDeploymentRequest{Name: d.Name})
	if err != nil {
		t.Fatal(err)
	}
	a := recovered.Steps[0].Attempts[0]
	if a.RecoveryStatus != "accepted" || a.RequestId != "lost-ack" || a.Actor != "alice" || !a.AllowDestructive || !a.IKnowThisBreaksTheCluster || a.Operation.Id != first.OperationId || a.Operation.Status != operations.StatusPending {
		t.Fatalf("lost request identity/observation: %+v", a)
	}
	if len(recovered.Steps[1].Attempts) != 0 || len(provider.gets) != gets {
		t.Fatal("recovery submitted prerequisites or scanned provider")
	}
	replay, err := reopened.ApplyDeploymentStep(ctx, request)
	if err != nil || replay.OperationId != first.OperationId {
		t.Fatalf("same-key replay: %v %v", replay, err)
	}
	if len(provider.gets) != gets {
		t.Fatal("accepted retransmission reran mutable preview/admission")
	}
	bob := auth.ContextWithPrincipal(context.Background(), auth.Principal{UserID: "bob", Role: auth.RoleEditor})
	if _, err := reopened.ApplyDeploymentStep(bob, request); status.Code(err) != codes.AlreadyExists {
		t.Fatal("actor stole request", err)
	}
	changed := proto.Clone(request).(*apiv1.ApplyDeploymentStepRequest)
	changed.AllowDestructive = false
	if _, err := reopened.ApplyDeploymentStep(ctx, changed); status.Code(err) != codes.AlreadyExists {
		t.Fatal("consent flags changed", err)
	}
	changed = proto.Clone(request).(*apiv1.ApplyDeploymentStepRequest)
	changed.RequestId = "fresh"
	if _, err := reopened.ApplyDeploymentStep(ctx, changed); status.Code(err) != codes.FailedPrecondition {
		t.Fatal("active request allowed fresh key", err)
	}
	changed = proto.Clone(request).(*apiv1.ApplyDeploymentStepRequest)
	changed.ExpectedIntentRevision = "swapped"
	if _, err := reopened.ApplyDeploymentStep(ctx, changed); status.Code(err) != codes.Aborted {
		t.Fatal("snapshot revision swapped", err)
	}
	var count int
	if err := db.QueryRow(`SELECT count(*) FROM operations`).Scan(&count); err != nil || count != 1 {
		t.Fatal("replay admitted duplicate native operation")
	}
}
func TestUnacceptedStepAssociationIsNotFabricatedAsFailure(t *testing.T) {
	provider := &fakeProvider{}
	resources, ops, db := requestHandlers(t, provider, 0)
	store := blueprints.New(db)
	h := newBlueprintHandler(store, templates.Default(), resources, ops.store)
	ctx := context.Background()
	d := createBlueprintInstance(t, h, ctx)
	// Crash window: association has committed but native Apply has not run.
	if _, err := store.Associate(ctx, d.Name, "first", d.Steps[0].IntentRevision, blueprints.Attempt{RequestID: "uncertain", Actor: auth.DefaultUserID}); err != nil {
		t.Fatal(err)
	}
	got, err := h.GetDeployment(ctx, &apiv1.GetDeploymentRequest{Name: d.Name})
	if err != nil {
		t.Fatal(err)
	}
	a := got.Steps[0].Attempts[0]
	if a.RecoveryStatus != "unknown" || a.Operation != nil || a.OperationId != "" {
		t.Fatal("uncertain association fabricated acceptance")
	}
	if _, err := h.ApplyDeploymentStep(ctx, &apiv1.ApplyDeploymentStepRequest{Name: d.Name, Id: "first", ExpectedIntentRevision: d.Steps[0].IntentRevision, RequestId: "new"}); status.Code(err) != codes.FailedPrecondition {
		t.Fatal("fresh request bypassed unknown")
	}
	if _, err := h.ApplyDeploymentStep(ctx, &apiv1.ApplyDeploymentStepRequest{Name: d.Name, Id: "first", ExpectedIntentRevision: d.Steps[0].IntentRevision, RequestId: "uncertain"}); err != nil {
		t.Fatal("explicit same-key retransmission failed", err)
	}
}
func TestBlueprintAuthorizationAndMissingStorageFailSafe(t *testing.T) {
	h := newBlueprintHandler(nil, nil, nil, nil)
	if _, err := h.ListBlueprints(context.Background(), &apiv1.ListBlueprintsRequest{}); status.Code(err) != codes.Unavailable {
		t.Fatal("missing storage did not fail safe", err)
	}
	viewer := auth.ContextWithPrincipal(context.Background(), auth.Principal{UserID: "viewer", Role: auth.RoleViewer})
	if _, err := h.CreateBlueprint(viewer, &apiv1.CreateBlueprintRequest{Name: "nope", Definition: blueprintDefinition(t)}); status.Code(err) != codes.PermissionDenied {
		t.Fatal("viewer wrote declaration", err)
	}
	if _, err := h.ApplyDeploymentStep(viewer, &apiv1.ApplyDeploymentStepRequest{}); status.Code(err) != codes.PermissionDenied {
		t.Fatal("viewer applied saved intent", err)
	}
}

func TestRejectedDeploymentConsentDoesNotReserveAnUnrecoverableAttempt(t *testing.T) {
	provider := &fakeDryRunner{fakeProvider: &fakeProvider{}, result: &providers.DryRunResult{RequiredGates: []string{providers.GateAllowDestructive}}}
	resources, ops, db := requestHandlers(t, provider, 0)
	store := blueprints.New(db)
	h := newBlueprintHandler(store, templates.Default(), resources, ops.store)
	ctx := context.Background()
	d := createBlueprintInstance(t, h, ctx)
	request := &apiv1.ApplyDeploymentStepRequest{Name: d.Name, Id: "first", ExpectedIntentRevision: d.Steps[0].IntentRevision, RequestId: "correctable-consent"}
	if _, err := h.ApplyDeploymentStep(ctx, request); status.Code(err) != codes.FailedPrecondition {
		t.Fatal("missing destructive consent admitted", err)
	}
	attempts, err := store.Attempts(ctx, d.Name, "first")
	if err != nil || len(attempts) != 0 {
		t.Fatal("deterministic rejection stranded the instance", err)
	}
	request.AllowDestructive = true
	accepted, err := h.ApplyDeploymentStep(ctx, request)
	if err != nil || accepted.GetOperationId() == "" {
		t.Fatal("corrected explicit consent could not admit the same resource", err)
	}
	attempts, err = store.Attempts(ctx, d.Name, "first")
	if err != nil || len(attempts) != 1 || !attempts[0].AllowDestructive {
		t.Fatal("accepted request lost exact association", err)
	}
}
