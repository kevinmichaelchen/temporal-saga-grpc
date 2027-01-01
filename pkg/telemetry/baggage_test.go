package telemetry

import (
	"context"
	"net/http"
	"net/http/httptest"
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

func TestDropIdentifiers(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		in   []string
		want []string
	}{
		"no baggage":             {in: nil, want: nil},
		"only other baggage":     {in: []string{"color=red;p=1"}, want: []string{"color=red;p=1"}},
		"only identifiers":       {in: []string{"app.org.id=spoofed, app.workflow.id=spoofed"}, want: nil},
		"identifiers and others": {in: []string{"app.org.id=spoofed,color=red"}, want: []string{"color=red"}},
		"multiple headers":       {in: []string{"color=red", "app.org.id=spoofed"}, want: []string{"color=red"}},
		"malformed":              {in: []string{"app.org.id=spoofed,="}, want: nil},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var got []string

			handler := DropIdentifiers(http.HandlerFunc(func(_ http.ResponseWriter, req *http.Request) {
				got = req.Header.Values("Baggage")
			}))

			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/orgs/1", nil)
			for _, value := range test.in {
				req.Header.Add("Baggage", value)
			}

			handler.ServeHTTP(httptest.NewRecorder(), req)
			require.Equal(t, test.want, got)
		})
	}
}
