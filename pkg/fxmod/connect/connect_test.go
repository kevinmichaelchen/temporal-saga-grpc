package connect

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"buf.build/gen/go/kevinmichaelchen/orgapis/connectrpc/go/v2/org/v1beta1/orgv1beta1connect"
	org "buf.build/gen/go/kevinmichaelchen/orgapis/protocolbuffers/go/org/v1beta1"
	"connectrpc.com/connect/v2"
	"github.com/stretchr/testify/require"
)

const rpcPath = "/org.v1beta1.OrgService/"

var errDatabase = errors.New("secret database details")

type orgService struct {
	orgv1beta1connect.UnimplementedOrgServiceHandler
}

func (orgService) CreateOrg(
	_ context.Context,
	req *org.CreateOrgRequest,
) (*org.CreateOrgResponse, error) {
	return &org.CreateOrgResponse{
		Org: &org.Org{Id: req.GetId(), Name: req.GetName()},
	}, nil
}

func (orgService) GetOrg(
	context.Context,
	*org.GetOrgRequest,
) (*org.GetOrgResponse, error) {
	return nil, connect.NewError(connect.CodeNotFound, "unable to retrieve item").WithCause(errDatabase)
}

func call(t *testing.T, opts *ModuleOptions, method, path, body string) (int, string) {
	t.Helper()

	opts.Service = orgv1beta1connect.OrgServiceName

	server := NewServer(opts, nil)
	orgv1beta1connect.RegisterOrgServiceHandler(server, orgService{})

	mux := http.NewServeMux()
	require.NoError(t, MountServer(mux, server))
	MountHealthAndReflection(opts, mux)

	req := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, req)

	res, err := io.ReadAll(recorder.Body)
	require.NoError(t, err)

	return recorder.Code, string(res)
}

func TestMountServer(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		opts       ModuleOptions
		method     string
		path       string
		body       string
		expectCode int
		expectBody string
	}{
		"Connect": {
			method:     http.MethodPost,
			path:       rpcPath + "CreateOrg",
			body:       `{"id":"1","name":"Org 1"}`,
			expectCode: http.StatusOK,
			expectBody: "Org 1",
		},
		"REST": {
			method:     http.MethodPost,
			path:       "/orgs/1",
			body:       `{"name":"Org 1"}`,
			expectCode: http.StatusOK,
			expectBody: "Org 1",
		},
		"REST omits empty fields, just like Connect does": {
			method:     http.MethodPost,
			path:       "/orgs/1",
			body:       `{}`,
			expectCode: http.StatusOK,
			expectBody: `{"org":{"id":"1"}}`,
		},
		"Health": {
			method:     http.MethodPost,
			path:       "/grpc.health.v1.Health/Check",
			body:       `{"service":"org.v1beta1.OrgService"}`,
			expectCode: http.StatusOK,
			expectBody: "SERVING",
		},
		"Invalid requests pass through by default": {
			method:     http.MethodPost,
			path:       rpcPath + "CreateOrg",
			body:       `{"id":"1"}`,
			expectCode: http.StatusOK,
		},
		"Invalid requests are rejected when validation is enabled": {
			opts:       ModuleOptions{ValidateRequests: true},
			method:     http.MethodPost,
			path:       "/orgs/1",
			body:       `{}`,
			expectCode: http.StatusBadRequest,
			expectBody: "name",
		},
		"Only an error's public message gets sent to clients": {
			method:     http.MethodGet,
			path:       "/orgs/1",
			expectCode: http.StatusNotFound,
			expectBody: "unable to retrieve item",
		},
	}

	for testName, test := range tests {
		t.Run(testName, func(t *testing.T) {
			t.Parallel()

			code, body := call(t, &test.opts, test.method, test.path, test.body)
			require.Equal(t, test.expectCode, code, body)
			require.Contains(t, body, test.expectBody)
			require.NotContains(t, body, errDatabase.Error())
		})
	}
}
