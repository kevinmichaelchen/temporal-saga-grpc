package service

import (
	"context"
	"testing"
	"time"
	"uuid"

	temporalConnect "buf.build/gen/go/kevinmichaelchen/temporalapis/connectrpc/go/v2/temporal/v1beta1/temporalv1beta1connect"
	temporalPB "buf.build/gen/go/kevinmichaelchen/temporalapis/protocolbuffers/go/temporal/v1beta1"
	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connectinprocess"
	"connectrpc.com/validate"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/baggage"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/mocks"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/kevinmichaelchen/temporal-saga-grpc/pkg/telemetry"
	"github.com/kevinmichaelchen/temporal-saga-grpc/pkg/temporal/workflow"
)

func newClient(temporalClient client.Client) temporalConnect.TemporalServiceClient {
	server := connect.NewServer(validate.NewServerInterceptor())
	temporalConnect.RegisterTemporalServiceHandler(server, NewService(temporalClient))

	return temporalConnect.NewTemporalServiceClient(
		connect.NewClient(connectinprocess.New(server)),
	)
}

func buildValid() *temporalPB.CreateOnboardingWorkflowRequest {
	now := time.Now()

	return &temporalPB.CreateOnboardingWorkflowRequest{
		WorkflowOptions: &temporalPB.WorkflowOptions{
			WorkflowId: uuid.New().String(),
		},
		License: &temporalPB.License{
			Start: timestamppb.New(now),
			End:   timestamppb.New(now.Add(time.Hour * 24 * 30)),
		},
		Org: &temporalPB.Org{
			Name: "Org 1",
		},
		Profile: &temporalPB.Profile{
			FullName: "Kevin Chen",
		},
	}
}

func TestCreateOnboardingWorkflow(t *testing.T) {
	t.Parallel()

	req := buildValid()
	workflowID := req.GetWorkflowOptions().GetWorkflowId()

	run := mocks.NewWorkflowRun(t)
	run.On("GetID").Return(workflowID)
	run.On("GetRunID").Return("run-id")

	var (
		args workflow.InputArgs
		bag  baggage.Baggage
	)

	temporalClient := mocks.NewClient(t)
	temporalClient.
		On("ExecuteWorkflow", mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Run(func(call mock.Arguments) {
			ctx, ok := call.Get(0).(context.Context)
			require.True(t, ok)

			bag = baggage.FromContext(ctx)

			options, ok := call.Get(1).(client.StartWorkflowOptions)
			require.True(t, ok)
			require.Equal(t, workflowID, options.ID)
			require.Equal(t, workflow.TaskQueue, options.TaskQueue)

			args, ok = call.Get(3).(workflow.InputArgs)
			require.True(t, ok)
		}).
		Return(run, nil)

	ctx, info := connect.NewClientContext(t.Context())

	res, err := newClient(temporalClient).CreateOnboardingWorkflow(ctx, req)
	require.NoError(t, err)

	require.Equal(t, "v1beta1", info.ResponseHeader().Get("API-Version"))
	require.Equal(t, workflowID, res.GetWorkflowId())

	// The IDs we hand out are the ones that the workflow is going to use
	require.Equal(t, args.Org.ID, res.GetOrgId())
	require.Equal(t, args.Profile.ID, res.GetProfileId())
	require.Equal(t, args.License.ID, res.GetLicenseId())
	require.Equal(t, args.Org.ID, args.Profile.OrgID)
	require.Equal(t, args.Profile.ID, args.License.UserID)

	// The workflow's traces can be searched by these
	require.Equal(t, workflowID, bag.Member(telemetry.KeyWorkflowID).Value())
	require.Equal(t, args.Org.ID, bag.Member(telemetry.KeyOrgID).Value())
}

func TestCreateOnboardingWorkflow_Invalid(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		mutate    func(req *temporalPB.CreateOnboardingWorkflowRequest)
		expectErr string
	}{
		"Workflow ID should be UUID": {
			mutate: func(req *temporalPB.CreateOnboardingWorkflowRequest) {
				req.WorkflowOptions.WorkflowId = "foobar"
			},
			expectErr: "workflow_options.workflow_id: must be a valid UUID",
		},
		"License end date must be after start date": {
			mutate: func(req *temporalPB.CreateOnboardingWorkflowRequest) {
				req.License.End = timestamppb.New(req.GetLicense().GetStart().AsTime().Add(-1 * time.Hour))
			},
			expectErr: "license: end time must be after start time",
		},
	}

	for testName, test := range tests {
		t.Run(testName, func(t *testing.T) {
			t.Parallel()

			req := buildValid()
			test.mutate(req)

			// The mock fails the test if the workflow gets started
			_, err := newClient(mocks.NewClient(t)).CreateOnboardingWorkflow(t.Context(), req)
			require.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
			require.ErrorContains(t, err, test.expectErr)
		})
	}
}
