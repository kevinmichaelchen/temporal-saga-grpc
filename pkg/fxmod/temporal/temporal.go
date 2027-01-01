// Package temporal provides an FX module for a Temporal client.
package temporal

import (
	"context"
	"fmt"
	"log/slog"

	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/contrib/opentelemetry"
	"go.temporal.io/sdk/log"
	"go.uber.org/fx"

	"github.com/kevinmichaelchen/temporal-saga-grpc/pkg/temporal"
)

// Module - An FX module for a Temporal client.
var Module = fx.Module("temporal",
	fx.Provide(
		NewClient,
	),
)

// NewClient - Returns a new Temporal client.
func NewClient(lifecycle fx.Lifecycle, logger *slog.Logger) (client.Client, error) {
	interceptors, err := temporal.ClientInterceptors()
	if err != nil {
		return nil, err
	}

	temporalClient, err := client.Dial(
		client.Options{
			Interceptors: interceptors,
			Logger:       log.NewStructuredLogger(logger),
			// Reports the SDK's metrics (e.g., activity failures and workflow
			// latency) through the global OpenTelemetry meter provider.
			MetricsHandler: opentelemetry.NewMetricsHandler(
				opentelemetry.MetricsHandlerOptions{},
			),
		},
	)
	if err != nil {
		return nil, fmt.Errorf("unable to dial Temporal client: %w", err)
	}

	lifecycle.Append(fx.Hook{
		OnStart: nil,
		OnStop: func(ctx context.Context) error {
			temporalClient.Close()

			return nil
		},
	})

	return temporalClient, nil
}
