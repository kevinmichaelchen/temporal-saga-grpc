// Package service implements this service's API handlers.
package service

import (
	"context"
	"log/slog"
	"uuid"

	temporalConnect "buf.build/gen/go/kevinmichaelchen/temporalapis/connectrpc/go/v2/temporal/v1beta1/temporalv1beta1connect"
	temporalPB "buf.build/gen/go/kevinmichaelchen/temporalapis/protocolbuffers/go/temporal/v1beta1"
	"connectrpc.com/connect/v2"
	"go.temporal.io/sdk/client"

	"github.com/kevinmichaelchen/temporal-saga-grpc/pkg/api"
	"github.com/kevinmichaelchen/temporal-saga-grpc/pkg/telemetry"
	"github.com/kevinmichaelchen/temporal-saga-grpc/pkg/temporal/workflow"
)

var _ temporalConnect.TemporalServiceHandler = (*Service)(nil)

// Service - An HTTP API for starting Temporal workflows.
type Service struct {
	client client.Client
}

// NewService - Constructs a new service for starting Temporal workflows.
func NewService(c client.Client) *Service {
	return &Service{
		client: c,
	}
}

// CreateOnboardingWorkflow - A handler for starting a new Temporal workflow
// that results in the creation of a license and associated objects.
func (s *Service) CreateOnboardingWorkflow(
	ctx context.Context,
	req *temporalPB.CreateOnboardingWorkflowRequest,
) (*temporalPB.CreateOnboardingWorkflowResponse, error) {
	// The business identifier of the workflow execution
	workflowID := req.GetWorkflowOptions().GetWorkflowId()
	if workflowID == "" {
		// Temporal would generate one, too, but we need it for our telemetry.
		workflowID = uuid.New().String()
	}

	options := client.StartWorkflowOptions{
		ID:        workflowID,
		TaskQueue: workflow.TaskQueue,
		// Shown next to the workflow in Temporal's UI
		StaticSummary: "Onboard a customer: create an org, a profile, and a license",
	}

	orgID := uuid.New().String()
	profileID := uuid.New().String()
	licenseID := uuid.New().String()

	// Temporal's tracing interceptor passes baggage on to the worker, which passes
	// it on to the services that it calls.
	ctx, err := telemetry.WithIdentifiers(ctx, telemetry.Identifiers{
		WorkflowID: workflowID,
		OrgID:      orgID,
	})
	if err != nil {
		// Telemetry isn't worth failing the request over.
		slog.WarnContext(ctx, "unable to add identifiers to baggage", "err", err)
	}

	args := workflow.InputArgs{
		Org: workflow.Org{
			ID:   orgID,
			Name: req.GetOrg().GetName(),
		},
		Profile: workflow.Profile{
			ID:       profileID,
			FullName: req.GetProfile().GetFullName(),
			OrgID:    orgID,
		},
		License: workflow.License{
			ID:     licenseID,
			Start:  req.GetLicense().GetStart().AsTime(),
			End:    req.GetLicense().GetEnd().AsTime(),
			UserID: profileID,
		},
	}

	run, err := s.client.ExecuteWorkflow(
		ctx,
		options,
		workflow.CreateLicense,
		args,
	)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnknown, "unable to execute Temporal workflow").WithCause(err)
	}

	printResults(args, run.GetID(), run.GetRunID())

	res := &temporalPB.CreateOnboardingWorkflowResponse{
		WorkflowId: run.GetID(),
		OrgId:      orgID,
		ProfileId:  profileID,
		LicenseId:  licenseID,
	}

	api.SetVersionHeader(ctx)

	return res, nil
}

func printResults(args workflow.InputArgs, workflowID, runID string) {
	slog.Info("Successfully completed Workflow",
		"org_name", args.Org.Name,
		"profile_name", args.Profile.FullName,
		"temporal.workflow_id", workflowID,
		"temporal.run_id", runID,
	)
}
