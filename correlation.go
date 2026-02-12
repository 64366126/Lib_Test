package obs

import (
	"context"

	oteltrace "go.opentelemetry.io/otel/trace"
)

// Correlation contains IDs that connect logs, traces and requests together.
type Correlation struct {
	TraceID   string `json:"trace_id,omitempty"`
	SpanID    string `json:"span_id,omitempty"`
	RequestID string `json:"request_id,omitempty"`
	UserID    string `json:"user_id,omitempty"`
	TenantID  string `json:"tenant_id,omitempty"`
}

// CorrelationFromContext returns the current correlation IDs from context.
func CorrelationFromContext(ctx context.Context) Correlation {
	out := Correlation{}
	if ctx == nil {
		return out
	}

	sc := oteltrace.SpanContextFromContext(ctx)
	if sc.IsValid() {
		out.TraceID = sc.TraceID().String()
		out.SpanID = sc.SpanID().String()
	}
	if requestID, ok := RequestIDFromContext(ctx); ok {
		out.RequestID = requestID
	}
	if userID, ok := UserIDFromContext(ctx); ok {
		out.UserID = userID
	}
	if tenantID, ok := TenantIDFromContext(ctx); ok {
		out.TenantID = tenantID
	}

	return out
}
