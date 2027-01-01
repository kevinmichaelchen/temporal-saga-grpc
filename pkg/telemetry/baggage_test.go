package telemetry

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/baggage"
	"go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

func TestIdentifiers(t *testing.T) {
	t.Parallel()

	recorder := tracetest.NewSpanRecorder()
	tracer := trace.NewTracerProvider(
		trace.WithSpanProcessor(NewBaggageProcessor()),
		trace.WithSpanProcessor(recorder),
	).Tracer("test")

	// Clients can send arbitrary baggage, including our own keys
	untrusted, err := baggage.Parse("color=red," + KeyOrgID + "=spoofed")
	require.NoError(t, err)

	ctx := baggage.ContextWithBaggage(context.Background(), untrusted)
	ctx, parent := tracer.Start(ctx, "parent")

	ctx, err = WithIdentifiers(ctx, Identifiers{WorkflowID: "customer/42, é", OrgID: "org-id"})
	require.NoError(t, err)

	_, child := tracer.Start(ctx, "child")
	child.End()
	parent.End()

	spans := recorder.Ended()
	require.Len(t, spans, 2)

	for _, span := range spans {
		require.ElementsMatch(t, []attribute.KeyValue{
			attribute.String(KeyWorkflowID, "customer/42, é"),
			attribute.String(KeyOrgID, "org-id"),
		}, span.Attributes(), span.Name())
	}
}
