package workflow

import (
	"context"
	"sync"
	"testing"
	"time"

	"buf.build/gen/go/kevinmichaelchen/licenseapis/connectrpc/go/v2/license/v1beta1/licensev1beta1connect"
	license "buf.build/gen/go/kevinmichaelchen/licenseapis/protocolbuffers/go/license/v1beta1"
	"buf.build/gen/go/kevinmichaelchen/orgapis/connectrpc/go/v2/org/v1beta1/orgv1beta1connect"
	org "buf.build/gen/go/kevinmichaelchen/orgapis/protocolbuffers/go/org/v1beta1"
	"buf.build/gen/go/kevinmichaelchen/profileapis/connectrpc/go/v2/profile/v1beta1/profilev1beta1connect"
	profile "buf.build/gen/go/kevinmichaelchen/profileapis/protocolbuffers/go/profile/v1beta1"
	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connectinprocess"
	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/testsuite"
)

const (
	callOrg     = "CreateOrg"
	callProfile = "CreateProfile"
	callLicense = "CreateLicense"
)

// fakeServices records all RPCs, in order, and fails the first N calls to an RPC
// per the "failures" map.
type fakeServices struct {
	licensev1beta1connect.UnimplementedLicenseServiceHandler
	orgv1beta1connect.UnimplementedOrgServiceHandler
	profilev1beta1connect.UnimplementedProfileServiceHandler

	mu       sync.Mutex
	failures map[string]int
	calls    []string

	org     *org.CreateOrgRequest
	profile *profile.CreateProfileRequest
	license *license.CreateLicenseRequest
}

func (f *fakeServices) CreateOrg(
	_ context.Context,
	req *org.CreateOrgRequest,
) (*org.CreateOrgResponse, error) {
	f.org = req

	return &org.CreateOrgResponse{}, f.record(callOrg)
}

func (f *fakeServices) CreateProfile(
	_ context.Context,
	req *profile.CreateProfileRequest,
) (*profile.CreateProfileResponse, error) {
	f.profile = req

	return &profile.CreateProfileResponse{}, f.record(callProfile)
}

func (f *fakeServices) CreateLicense(
	_ context.Context,
	req *license.CreateLicenseRequest,
) (*license.CreateLicenseResponse, error) {
	f.license = req

	return &license.CreateLicenseResponse{}, f.record(callLicense)
}

func (f *fakeServices) record(call string) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.calls = append(f.calls, call)

	if f.failures[call] > 0 {
		f.failures[call]--

		return connect.NewError(connect.CodeUnavailable, "simulated outage")
	}

	return nil
}

// runWorkflow runs the workflow with its real activities, which talk to the fake
// services over an in-process transport. Temporal's test environment skips over
// the backoff between retries.
func runWorkflow(t *testing.T, fake *fakeServices, args InputArgs) error {
	t.Helper()

	server := connect.NewServer()
	orgv1beta1connect.RegisterOrgServiceHandler(server, fake)
	profilev1beta1connect.RegisterProfileServiceHandler(server, fake)
	licensev1beta1connect.RegisterLicenseServiceHandler(server, fake)

	client := connect.NewClient(connectinprocess.New(server))

	var suite testsuite.WorkflowTestSuite

	env := suite.NewTestWorkflowEnvironment()
	env.RegisterActivity(NewController(
		licensev1beta1connect.NewLicenseServiceClient(client),
		orgv1beta1connect.NewOrgServiceClient(client),
		profilev1beta1connect.NewProfileServiceClient(client),
	))

	env.ExecuteWorkflow(CreateLicense, args)
	require.True(t, env.IsWorkflowCompleted())

	return env.GetWorkflowError() //nolint:wrapcheck // Tests assert on this error
}

func buildArgs() InputArgs {
	start := time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC)

	return InputArgs{
		Org:     Org{ID: "org-id", Name: "Org 1"},
		Profile: Profile{ID: "profile-id", FullName: "Kevin Chen", OrgID: "org-id"},
		License: License{
			ID:     "license-id",
			Start:  start,
			End:    start.AddDate(1, 0, 0),
			UserID: "profile-id",
		},
	}
}

func TestCreateLicense(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		failures    map[string]int
		expectCalls []string
		expectErr   string
	}{
		"OK - Steps run in order": {
			expectCalls: []string{callOrg, callProfile, callLicense},
		},
		"OK - Only the step that failed gets retried": {
			failures:    map[string]int{callProfile: 2},
			expectCalls: []string{callOrg, callProfile, callProfile, callProfile, callLicense},
		},
		"Error - Later steps don't run after a step exhausts its retries": {
			failures:    map[string]int{callOrg: 5},
			expectCalls: []string{callOrg, callOrg, callOrg, callOrg, callOrg},
			expectErr:   "unable to create org",
		},
		// This documents a limitation: there are no compensating activities, so
		// the org and the profile are left behind.
		"Error - Steps that already completed aren't compensated": {
			failures: map[string]int{callLicense: 5},
			expectCalls: []string{
				callOrg, callProfile,
				callLicense, callLicense, callLicense, callLicense, callLicense,
			},
			expectErr: "unable to create license",
		},
	}

	for testName, test := range tests {
		t.Run(testName, func(t *testing.T) {
			t.Parallel()

			fake := &fakeServices{failures: test.failures}

			err := runWorkflow(t, fake, buildArgs())
			if test.expectErr == "" {
				require.NoError(t, err)
			} else {
				require.ErrorContains(t, err, test.expectErr)
			}

			require.Equal(t, test.expectCalls, fake.calls)
		})
	}
}

func TestCreateLicense_Requests(t *testing.T) {
	t.Parallel()

	fake := &fakeServices{}
	args := buildArgs()

	require.NoError(t, runWorkflow(t, fake, args))

	require.Equal(t, args.Org.ID, fake.org.GetId())
	require.Equal(t, args.Org.Name, fake.org.GetName())

	require.Equal(t, args.Profile.ID, fake.profile.GetId())
	require.Equal(t, args.Profile.FullName, fake.profile.GetFullName())
	require.Equal(t, args.Org.ID, fake.profile.GetOrgId())

	require.Equal(t, args.License.ID, fake.license.GetId())
	require.Equal(t, args.Profile.ID, fake.license.GetUserId())
	require.Equal(t, args.License.Start, fake.license.GetStart().AsTime())
	require.Equal(t, args.License.End, fake.license.GetEnd().AsTime())
}
