package server

import (
	"context"
	"database/sql"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"

	"github.com/openctl/openctl/internal/controller/auth"
	"github.com/openctl/openctl/internal/controller/blueprints"
	"github.com/openctl/openctl/internal/controller/operations"
	"github.com/openctl/openctl/internal/templates"
	apiv1 "github.com/openctl/openctl/pkg/api/v1"
)

type blueprintHandler struct {
	apiv1.UnimplementedBlueprintServiceServer
	store      *blueprints.Store
	templates  *templates.Registry
	resources  *resourceHandler
	operations *operations.Store
}

func newBlueprintHandler(store *blueprints.Store, templates *templates.Registry, resources *resourceHandler, operations *operations.Store) *blueprintHandler {
	return &blueprintHandler{store: store, templates: templates, resources: resources, operations: operations}
}
func (h *blueprintHandler) ready(ctx context.Context, role auth.Role) error {
	if err := authorize(ctx, role); err != nil {
		return err
	}
	if h.store == nil {
		return status.Error(codes.Unavailable, "blueprint storage is not configured")
	}
	return nil
}
func blueprintError(err error) error {
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return status.Error(codes.NotFound, "saved record not found")
	case errors.Is(err, blueprints.ErrConflict):
		return status.Error(codes.Aborted, err.Error())
	case errors.Is(err, blueprints.ErrBlocked):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, blueprints.ErrInvalid):
		return status.Error(codes.InvalidArgument, err.Error())
	default:
		return status.Error(codes.Internal, "blueprint bookkeeping unavailable")
	}
}
func blueprintMap(s *structpb.Struct) map[string]any {
	if s == nil {
		return map[string]any{}
	}
	return s.AsMap()
}
func blueprintProto(b *blueprints.Blueprint) (*apiv1.Blueprint, error) {
	definition, err := structpb.NewStruct(b.Definition)
	if err != nil {
		return nil, blueprintError(err)
	}
	return &apiv1.Blueprint{Name: b.Name, Description: b.Description, Revision: b.Revision, Definition: definition, CreatedAt: b.CreatedAt, UpdatedAt: b.UpdatedAt}, nil
}
func (h *blueprintHandler) ListBlueprints(ctx context.Context, _ *apiv1.ListBlueprintsRequest) (*apiv1.ListBlueprintsResponse, error) {
	if err := h.ready(ctx, auth.RoleViewer); err != nil {
		return nil, err
	}
	list, err := h.store.ListBlueprints(ctx)
	if err != nil {
		return nil, blueprintError(err)
	}
	out := &apiv1.ListBlueprintsResponse{Blueprints: []*apiv1.Blueprint{}}
	for _, b := range list {
		pb, err := blueprintProto(b)
		if err != nil {
			return nil, err
		}
		out.Blueprints = append(out.Blueprints, pb)
	}
	return out, nil
}
func (h *blueprintHandler) GetBlueprint(ctx context.Context, req *apiv1.GetBlueprintRequest) (*apiv1.Blueprint, error) {
	if err := h.ready(ctx, auth.RoleViewer); err != nil {
		return nil, err
	}
	b, err := h.store.GetBlueprint(ctx, req.GetName())
	if err != nil {
		return nil, blueprintError(err)
	}
	return blueprintProto(b)
}
func (h *blueprintHandler) save(ctx context.Context, name, description, expected string, definition *structpb.Struct, create bool) (*apiv1.Blueprint, error) {
	if err := h.ready(ctx, auth.RoleEditor); err != nil {
		return nil, err
	}
	document := blueprintMap(definition)
	if _, err := blueprints.Parse(document, h.templates); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	b, err := h.store.SaveBlueprint(ctx, blueprints.Blueprint{Name: name, Description: description, Definition: document}, expected, create)
	if err != nil {
		return nil, blueprintError(err)
	}
	return blueprintProto(b)
}
func (h *blueprintHandler) CreateBlueprint(ctx context.Context, req *apiv1.CreateBlueprintRequest) (*apiv1.Blueprint, error) {
	return h.save(ctx, req.GetName(), req.GetDescription(), "", req.GetDefinition(), true)
}
func (h *blueprintHandler) UpdateBlueprint(ctx context.Context, req *apiv1.UpdateBlueprintRequest) (*apiv1.Blueprint, error) {
	return h.save(ctx, req.GetName(), req.GetDescription(), req.GetExpectedRevision(), req.GetDefinition(), false)
}
func (h *blueprintHandler) DeleteBlueprint(ctx context.Context, req *apiv1.DeleteBlueprintRequest) (*apiv1.DeleteBlueprintResponse, error) {
	if err := h.ready(ctx, auth.RoleEditor); err != nil {
		return nil, err
	}
	if err := h.store.DeleteBlueprint(ctx, req.GetName(), req.GetExpectedRevision()); err != nil {
		return nil, blueprintError(err)
	}
	return &apiv1.DeleteBlueprintResponse{}, nil
}
func stepProto(s *blueprints.Step) (*apiv1.DeploymentStep, error) {
	resource, err := resourceToProto(s.Resource)
	if err != nil {
		return nil, blueprintError(err)
	}
	return &apiv1.DeploymentStep{Id: s.ID, Title: s.Title, CreateOnly: s.CreateOnly, Resource: resource, IntentRevision: s.IntentRevision}, nil
}
func (h *blueprintHandler) render(ctx context.Context, name, expected string, parameters *structpb.Struct) (*blueprints.Blueprint, map[string]any, []blueprints.Step, error) {
	b, err := h.store.GetBlueprint(ctx, name)
	if err != nil {
		return nil, nil, nil, blueprintError(err)
	}
	if expected == "" || expected != b.Revision {
		return nil, nil, nil, status.Error(codes.Aborted, "expected blueprint revision does not match")
	}
	values, steps, err := blueprints.Render(b.Definition, blueprintMap(parameters), h.templates)
	if err != nil {
		return nil, nil, nil, status.Error(codes.InvalidArgument, err.Error())
	}
	return b, values, steps, nil
}
func (h *blueprintHandler) RenderBlueprint(ctx context.Context, req *apiv1.RenderBlueprintRequest) (*apiv1.RenderBlueprintResponse, error) {
	if err := h.ready(ctx, auth.RoleViewer); err != nil {
		return nil, err
	}
	b, values, steps, err := h.render(ctx, req.GetName(), req.GetExpectedRevision(), req.GetParameters())
	if err != nil {
		return nil, err
	}
	params, err := structpb.NewStruct(values)
	if err != nil {
		return nil, blueprintError(err)
	}
	out := &apiv1.RenderBlueprintResponse{BlueprintRevision: b.Revision, Parameters: params}
	for i := range steps {
		pb, err := stepProto(&steps[i])
		if err != nil {
			return nil, err
		}
		out.Steps = append(out.Steps, pb)
	}
	return out, nil
}
func (h *blueprintHandler) CreateDeployment(ctx context.Context, req *apiv1.CreateDeploymentRequest) (*apiv1.Deployment, error) {
	if err := h.ready(ctx, auth.RoleEditor); err != nil {
		return nil, err
	}
	b, values, steps, err := h.render(ctx, req.GetBlueprintName(), req.GetExpectedBlueprintRevision(), req.GetParameters())
	if err != nil {
		return nil, err
	}
	d, err := h.store.CreateDeployment(ctx, blueprints.Deployment{Name: req.GetName(), BlueprintName: b.Name, BlueprintRevision: b.Revision, Parameters: values, Steps: steps})
	if err != nil {
		return nil, blueprintError(err)
	}
	return h.deploymentProto(ctx, d)
}
func (h *blueprintHandler) deploymentProto(ctx context.Context, d *blueprints.Deployment) (*apiv1.Deployment, error) {
	params, err := structpb.NewStruct(d.Parameters)
	if err != nil {
		return nil, blueprintError(err)
	}
	out := &apiv1.Deployment{Name: d.Name, BlueprintName: d.BlueprintName, BlueprintRevision: d.BlueprintRevision, Parameters: params, CreatedAt: d.CreatedAt}
	for i := range d.Steps {
		step := &d.Steps[i]
		pb, err := stepProto(step)
		if err != nil {
			return nil, err
		}
		attempts, err := h.store.Attempts(ctx, d.Name, step.ID)
		if err != nil {
			return nil, blueprintError(err)
		}
		for _, a := range attempts {
			op, state, err := h.store.Lookup(ctx, step, a)
			if err != nil {
				return nil, blueprintError(err)
			}
			attempt := &apiv1.DeploymentAttempt{RequestId: a.RequestID, Actor: a.Actor, AllowDestructive: a.AllowDestructive, IKnowThisBreaksTheCluster: a.BreakCluster, AssociatedAt: a.AssociatedAt, RecoveryStatus: state}
			if op != nil {
				attempt.OperationId = op.ID
			}
			if state == "accepted" {
				if h.operations == nil {
					return nil, status.Error(codes.Unavailable, "native operation history is not configured")
				}
				full, err := h.operations.GetByRequest(ctx, a.RequestID)
				if err != nil {
					var pruned *operations.RequestPrunedError
					if errors.As(err, &pruned) {
						attempt.RecoveryStatus = "pruned"
						attempt.OperationId = pruned.OperationID
					} else {
						return nil, blueprintError(err)
					}
				} else {
					if full.ID != op.ID || full.ParentID != "" || full.Type != operations.TypeApply || full.APIVersion != step.Resource.APIVersion || full.Kind != step.Resource.Kind || full.ResourceName != step.Resource.Metadata.Name || full.CreateOnly != step.CreateOnly {
						return nil, blueprintError(blueprints.ErrBlocked)
					}
					attempt.Operation, err = opToProto(full)
					if err != nil {
						return nil, blueprintError(err)
					}
				}
			}
			pb.Attempts = append(pb.Attempts, attempt)
		}
		out.Steps = append(out.Steps, pb)
	}
	return out, nil
}
func (h *blueprintHandler) GetDeployment(ctx context.Context, req *apiv1.GetDeploymentRequest) (*apiv1.Deployment, error) {
	if err := h.ready(ctx, auth.RoleViewer); err != nil {
		return nil, err
	}
	d, err := h.store.GetDeployment(ctx, req.GetName())
	if err != nil {
		return nil, blueprintError(err)
	}
	return h.deploymentProto(ctx, d)
}
func (h *blueprintHandler) ListDeployments(ctx context.Context, _ *apiv1.ListDeploymentsRequest) (*apiv1.ListDeploymentsResponse, error) {
	if err := h.ready(ctx, auth.RoleViewer); err != nil {
		return nil, err
	}
	list, err := h.store.ListDeployments(ctx)
	if err != nil {
		return nil, blueprintError(err)
	}
	out := &apiv1.ListDeploymentsResponse{Deployments: []*apiv1.Deployment{}}
	for _, d := range list {
		pb, err := h.deploymentProto(ctx, d)
		if err != nil {
			return nil, err
		}
		out.Deployments = append(out.Deployments, pb)
	}
	return out, nil
}
func (h *blueprintHandler) DeleteDeployment(ctx context.Context, req *apiv1.DeleteDeploymentRequest) (*apiv1.DeleteDeploymentResponse, error) {
	if err := h.ready(ctx, auth.RoleEditor); err != nil {
		return nil, err
	}
	if err := h.store.DeleteDeployment(ctx, req.GetName(), req.GetConfirmRecordOnly()); err != nil {
		return nil, blueprintError(err)
	}
	return &apiv1.DeleteDeploymentResponse{}, nil
}
func (h *blueprintHandler) PreviewDeploymentStep(ctx context.Context, req *apiv1.PreviewDeploymentStepRequest) (*apiv1.PreviewDeploymentStepResponse, error) {
	if err := h.ready(ctx, auth.RoleViewer); err != nil {
		return nil, err
	}
	if h.resources == nil {
		return nil, status.Error(codes.Unavailable, "native resource preview is not configured")
	}
	d, err := h.store.GetDeployment(ctx, req.GetName())
	if err != nil {
		return nil, blueprintError(err)
	}
	step, err := blueprints.FindStep(d, req.GetId())
	if err != nil {
		return nil, blueprintError(err)
	}
	resource, err := resourceToProto(step.Resource)
	if err != nil {
		return nil, blueprintError(err)
	}
	preview, err := h.resources.DryRunApply(ctx, &apiv1.DryRunApplyRequest{Resource: resource})
	if err != nil {
		return nil, err
	}
	return &apiv1.PreviewDeploymentStepResponse{Resource: resource, IntentRevision: step.IntentRevision, Preview: preview, CreateOnly: step.CreateOnly}, nil
}
func (h *blueprintHandler) ApplyDeploymentStep(ctx context.Context, req *apiv1.ApplyDeploymentStepRequest) (*apiv1.ApplyResponse, error) {
	if err := h.ready(ctx, auth.RoleEditor); err != nil {
		return nil, err
	}
	if h.operations == nil || h.resources == nil || h.resources.ops == nil || h.resources.dispatcher == nil {
		return nil, status.Error(codes.FailedPrecondition, "durable native operations are required")
	}
	actor := auth.DefaultUserID
	if principal, ok := auth.PrincipalFromContext(ctx); ok {
		actor = principal.ActorID()
	}
	deployment, err := h.store.GetDeployment(ctx, req.GetName())
	if err != nil {
		return nil, blueprintError(err)
	}
	step, err := blueprints.FindStep(deployment, req.GetId())
	if err != nil {
		return nil, blueprintError(err)
	}
	if step.IntentRevision != req.GetExpectedIntentRevision() {
		return nil, blueprintError(blueprints.ErrConflict)
	}
	resource, err := resourceToProto(step.Resource)
	if err != nil {
		return nil, blueprintError(err)
	}
	binding, err := operations.NewApplyRequest(req.GetRequestId(), actor, step.Resource, step.CreateOnly, req.GetAllowDestructive(), req.GetIKnowThisBreaksTheCluster())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request binding")
	}
	accepted, err := h.operations.ReplayRequest(ctx, binding)
	if err != nil {
		return nil, operationSubmissionError(err)
	}
	// Accepted replays must not be held hostage by changed provider state. Native
	// Apply still enforces authority and exact durable actor/intent binding.
	if accepted == nil {
		preview, err := h.resources.DryRunApply(ctx, &apiv1.DryRunApplyRequest{Resource: resource})
		if err != nil {
			return nil, err
		}
		if len(preview.GetValidationErrors()) != 0 {
			return nil, status.Error(codes.FailedPrecondition, "native preview reports validation failures; inspect the step preview")
		}
		for _, gate := range preview.GetRequiredGates() {
			if (gate == "allow_destructive" && req.GetAllowDestructive()) || (gate == "i_know_this_breaks_the_cluster" && req.GetIKnowThisBreaksTheCluster()) {
				continue
			}
			return nil, status.Error(codes.FailedPrecondition, "native preview requires explicit destructive consent")
		}
	}
	// Recheck transactional association fences after mutable preview, but before
	// native admission. Preview/consent rejection does not reserve an unknown key.
	if _, err := h.store.Associate(ctx, req.GetName(), req.GetId(), req.GetExpectedIntentRevision(), blueprints.Attempt{RequestID: req.GetRequestId(), Actor: actor, AllowDestructive: req.GetAllowDestructive(), BreakCluster: req.GetIKnowThisBreaksTheCluster()}); err != nil {
		return nil, blueprintError(err)
	}
	return h.resources.Apply(ctx, &apiv1.ApplyRequest{Resource: resource, RequestId: req.GetRequestId(), CreateOnly: step.CreateOnly, AllowDestructive: req.GetAllowDestructive(), IKnowThisBreaksTheCluster: req.GetIKnowThisBreaksTheCluster()})
}
