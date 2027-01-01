// Package interceptor provides an FX module for Connect interceptors.
package interceptor

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"connectrpc.com/connect/v2"
	"connectrpc.com/otelconnect"
	"go.uber.org/fx"
)

// Module - An FX module for Connect interceptors.
var Module = fx.Module("connect/interceptor",
	fx.Provide(
		NewServerInterceptors,
		NewClientInterceptors,
	),
)

// NewServerInterceptors - Creates interceptors for Connect Go servers.
func NewServerInterceptors() ([]connect.ServerInterceptor, error) {
	otelInterceptor, err := otelconnect.NewServerInterceptor(
		// Trust the client's tracing information. With this option, servers
		// will create child spans for each request.
		otelconnect.WithTrustRemote(),
	)
	if err != nil {
		return nil, fmt.Errorf("unable to construct otelconnect server interceptor: %w", err)
	}

	return []connect.ServerInterceptor{
		otelInterceptor,
		LogErrors,
	}, nil
}

// NewClientInterceptors - Creates interceptors for Connect Go clients.
func NewClientInterceptors() ([]connect.ClientInterceptor, error) {
	otelInterceptor, err := otelconnect.NewClientInterceptor()
	if err != nil {
		return nil, fmt.Errorf("unable to construct otelconnect client interceptor: %w", err)
	}

	return []connect.ClientInterceptor{
		otelInterceptor,
	}, nil
}

// LogErrors - A server interceptor that logs failed RPCs. Connect only sends an
// error's public message to clients, so this is where its cause is surfaced.
func LogErrors(next connect.ServerFunc) connect.ServerFunc {
	return func(ctx context.Context, spec connect.Spec, stream connect.ServerStream) error {
		err := next(ctx, spec, stream)
		if err != nil {
			slog.ErrorContext(ctx, "RPC failed",
				"procedure", spec.Procedure,
				"code", connect.CodeOf(err),
				"err", err,
				"cause", errors.Unwrap(err),
			)
		}

		return err
	}
}
