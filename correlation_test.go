package obs

import (
	"context"
	"testing"

	oteltrace "go.opentelemetry.io/otel/trace"
)

func TestCorrelationFromContext(t *testing.T) {
	traceID, err := oteltrace.TraceIDFromHex("00112233445566778899aabbccddeeff")
	if err != nil {
		t.Fatalf("TraceIDFromHex: %v", err)
	}
	spanID, err := oteltrace.SpanIDFromHex("0011223344556677")
	if err != nil {
		t.Fatalf("SpanIDFromHex: %v", err)
	}

	ctx := context.Background()
	ctx = WithRequestID(ctx, "req-1")
	ctx = WithUserID(ctx, "user-77")
	ctx = WithTenantID(ctx, "tenant-acme")
	ctx = oteltrace.ContextWithSpanContext(ctx, oteltrace.NewSpanContext(oteltrace.SpanContextConfig{
		TraceID:    traceID,
		SpanID:     spanID,
		TraceFlags: oteltrace.FlagsSampled,
	}))

	got := CorrelationFromContext(ctx)
	if got.TraceID != traceID.String() {
		t.Fatalf("trace_id mismatch: %s", got.TraceID)
	}
	if got.SpanID != spanID.String() {
		t.Fatalf("span_id mismatch: %s", got.SpanID)
	}
	if got.RequestID != "req-1" {
		t.Fatalf("request_id mismatch: %s", got.RequestID)
	}
	if got.UserID != "user-77" {
		t.Fatalf("user_id mismatch: %s", got.UserID)
	}
	if got.TenantID != "tenant-acme" {
		t.Fatalf("tenant_id mismatch: %s", got.TenantID)
	}
}
