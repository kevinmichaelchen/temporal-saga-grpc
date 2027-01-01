// Package telemetry provides helpers for OpenTelemetry baggage: key-value pairs
// that travel along with a trace, across services and Temporal workflows.
package telemetry

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"go.opentelemetry.io/contrib/processors/baggagecopy"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/baggage"
	"go.opentelemetry.io/otel/sdk/trace"
	oteltrace "go.opentelemetry.io/otel/trace"
)

const (
	// KeyWorkflowID - The business identifier of the onboarding workflow.
	KeyWorkflowID = "app.workflow.id"
	// KeyOrgID - The org that the work is being done for.
	KeyOrgID = "app.org.id"
)

// Identifiers - What we want to be able to search for across an entire trace.
//
// Baggage is sent in plain text with every request, so don't add secrets or
// personal information (e.g., names) here.
type Identifiers struct {
	WorkflowID string
	OrgID      string
}

// WithIdentifiers - Adds the identifiers to the context's baggage, so that they
// show up on all spans that get started from here on, in any service. They're
// also added to the current span, which started before they were known.
func WithIdentifiers(ctx context.Context, ids Identifiers) (context.Context, error) {
	bag := baggage.FromContext(ctx)

	for key, value := range map[string]string{
		KeyWorkflowID: ids.WorkflowID,
		KeyOrgID:      ids.OrgID,
	} {
		member, err := baggage.NewMemberRaw(key, value)
		if err != nil {
			return ctx, fmt.Errorf("unable to create baggage member %q: %w", key, err)
		}

		bag, err = bag.SetMember(member)
		if err != nil {
			return ctx, fmt.Errorf("unable to add %q to baggage: %w", key, err)
		}

		oteltrace.SpanFromContext(ctx).SetAttributes(attribute.String(key, value))
	}

	return baggage.ContextWithBaggage(ctx, bag), nil
}

// NewBaggageProcessor - Returns a span processor that copies our identifiers from
// baggage to every new span. Anything else is ignored, since clients can send us
// whatever baggage they like.
func NewBaggageProcessor() trace.SpanProcessor {
	return baggagecopy.NewSpanProcessor(func(member baggage.Member) bool {
		return member.Key() == KeyWorkflowID || member.Key() == KeyOrgID
	})
}

// DropIdentifiers - Removes our identifiers from the baggage of incoming requests,
// for routes that are only meant for clients. Otherwise, clients could make our
// spans show up under someone else's org. All other baggage is kept.
func DropIdentifiers(next http.Handler) http.Handler {
	const header = "Baggage"

	return http.HandlerFunc(func(writer http.ResponseWriter, req *http.Request) {
		values := req.Header.Values(header)
		if len(values) == 0 {
			next.ServeHTTP(writer, req)

			return
		}

		// Handlers aren't supposed to modify the request they're given.
		req = req.Clone(req.Context())

		bag, err := baggage.Parse(strings.Join(values, ","))
		bag = bag.DeleteMember(KeyWorkflowID).DeleteMember(KeyOrgID)

		if err != nil || bag.Len() == 0 {
			req.Header.Del(header)
		} else {
			req.Header.Set(header, bag.String())
		}

		next.ServeHTTP(writer, req)
	})
}
