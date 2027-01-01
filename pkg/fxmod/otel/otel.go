// Package otel provides an FX module for OpenTelemetry tracing and metrics.
package otel

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/sethvargo/go-envconfig/v2"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	"go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.45.0"
	"go.temporal.io/sdk/contrib/opentelemetry"
	"go.uber.org/fx"

	"github.com/kevinmichaelchen/temporal-saga-grpc/pkg/telemetry"
)

const shutdownTimeout = 5 * time.Second

// ModuleOptions - Options for configuring this OTel module.
type ModuleOptions struct {
	ServiceName string
}

// CreateModule - Creates an FX module for telemetry.
func CreateModule(opts ModuleOptions) fx.Option {
	return fx.Module("tracing",
		fx.Provide(
			func() *ModuleOptions {
				return &opts
			},
			NewResource,
			NewSpanExporter,
			NewTracerProvider,
			NewMetricExporter,
			NewMeterProvider,
			NewConfig,
		),
		fx.Invoke(Register),
	)
}

// Config - Config for OTel.
type Config struct {
	TraceConfig *TraceConfig `env:",prefix=TRACE_"`
}

// TraceConfig - Config for OTel tracing. Metrics are sent to the same collector.
type TraceConfig struct {
	URL string `env:"URL,default=localhost:4317"`
	Env string `env:"ENV,default=local"`
}

// NewConfig - Reads config for OTel.
func NewConfig() (*Config, error) {
	var cfg Config

	err := envconfig.Process(context.Background(), &cfg)
	if err != nil {
		return nil, fmt.Errorf("unable to load environment-based config: %w", err)
	}

	return &cfg, nil
}

// Register - Registers the tracer and meter providers.
func Register(tracerProvider *trace.TracerProvider, meterProvider *metric.MeterProvider) {
	// Register our providers as the globals so any imported instrumentation will
	// default to using them.
	otel.SetTracerProvider(tracerProvider)
	otel.SetMeterProvider(meterProvider)

	// Set the same Trace Propagator that Temporal uses by default
	otel.SetTextMapPropagator(opentelemetry.DefaultTextMapPropagator)
}

// NewSpanExporter - Returns a new span exporter.
func NewSpanExporter(
	cfg *Config,
) (trace.SpanExporter, error) {
	exp, err := otlptracegrpc.New(
		context.Background(),
		otlptracegrpc.WithEndpoint(cfg.TraceConfig.URL),
		otlptracegrpc.WithInsecure(),
	)
	if err != nil {
		return nil, fmt.Errorf("unable to create span exporter: %w", err)
	}

	return exp, nil
}

// NewMetricExporter - Returns a new metric exporter.
func NewMetricExporter(
	cfg *Config,
) (metric.Exporter, error) {
	exp, err := otlpmetricgrpc.New(
		context.Background(),
		otlpmetricgrpc.WithEndpoint(cfg.TraceConfig.URL),
		otlpmetricgrpc.WithInsecure(),
	)
	if err != nil {
		return nil, fmt.Errorf("unable to create metric exporter: %w", err)
	}

	return exp, nil
}

// NewResource - Returns a Resource with information about this application. It
// gets attached to all spans and metrics.
func NewResource(opts *ModuleOptions, cfg *Config) *resource.Resource {
	return resource.NewWithAttributes(
		semconv.SchemaURL,
		semconv.ServiceName(opts.ServiceName),
		semconv.DeploymentEnvironmentNameKey.String(cfg.TraceConfig.Env),
	)
}

// NewTracerProvider - Returns an OpenTelemetry TracerProvider that exports spans
// in batches.
func NewTracerProvider(
	lifecycle fx.Lifecycle,
	res *resource.Resource,
	exp trace.SpanExporter,
) *trace.TracerProvider {
	tracerProvider := trace.NewTracerProvider(
		// Always sample traces.
		trace.WithSampler(trace.AlwaysSample()),
		// Makes all spans searchable by our business identifiers.
		trace.WithSpanProcessor(telemetry.NewBaggageProcessor()),
		// Always be sure to batch in production.
		trace.WithBatcher(exp),
		trace.WithResource(res),
	)

	lifecycle.Append(shutdownHook("TracerProvider", tracerProvider.Shutdown))

	return tracerProvider
}

// NewMeterProvider - Returns an OpenTelemetry MeterProvider that periodically
// exports metrics.
func NewMeterProvider(
	lifecycle fx.Lifecycle,
	res *resource.Resource,
	exp metric.Exporter,
) *metric.MeterProvider {
	meterProvider := metric.NewMeterProvider(
		metric.WithReader(metric.NewPeriodicReader(exp)),
		metric.WithResource(res),
	)

	lifecycle.Append(shutdownHook("MeterProvider", meterProvider.Shutdown))

	return meterProvider
}

func shutdownHook(name string, shutdown func(context.Context) error) fx.Hook {
	return fx.StopHook(func(ctx context.Context) error {
		// Do not make the application hang when it is shutdown.
		ctx, cancel := context.WithTimeout(ctx, shutdownTimeout)
		defer cancel()

		slog.Info("Shutting down...", "provider", name)

		err := shutdown(ctx)
		if err != nil {
			return fmt.Errorf("unable to shut down %s: %w", name, err)
		}

		slog.Info("Successfully shut down", "provider", name)

		return nil
	})
}
