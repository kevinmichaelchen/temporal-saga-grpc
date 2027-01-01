// Package api provides helpers shared by all of our API handlers.
package api

import (
	"context"

	"connectrpc.com/connect/v2"
)

const (
	versionHeader = "API-Version"
	version       = "v1beta1"
)

// SetVersionHeader - Sets the API version on the response headers of the RPC
// that is being handled.
func SetVersionHeader(ctx context.Context) {
	if info, ok := connect.CallInfoForServerContext(ctx); ok {
		info.ResponseHeader().Set(versionHeader, version)
	}
}
