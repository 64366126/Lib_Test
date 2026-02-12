package log

import (
	"context"
	"testing"

	"github.com/64366126/Lib_Test/semconv"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

func TestWithContextAddsCorrelationFields(t *testing.T) {
	traceID, err := trace.TraceIDFromHex("00112233445566778899aabbccddeeff")
	if err != nil {
		t.Fatalf("TraceIDFromHex: %v", err)
	}
	spanID, err := trace.SpanIDFromHex("0011223344556677")
	if err != nil {
		t.Fatalf("SpanIDFromHex: %v", err)
	}

	ctx := context.Background()
	ctx = semconv.WithRequestID(ctx, "req-abc")
	ctx = semconv.WithUserID(ctx, "user-42")
	ctx = semconv.WithTenantID(ctx, "tenant-x")
	ctx = trace.ContextWithSpanContext(ctx, trace.NewSpanContext(trace.SpanContextConfig{
		TraceID:    traceID,
		SpanID:     spanID,
		TraceFlags: trace.FlagsSampled,
		Remote:     true,
	}))

	core, recorded := observer.New(zapcore.InfoLevel)
	base := zap.New(core)
	WithContext(base, ctx).Info("hello")

	logs := recorded.All()
	if len(logs) != 1 {
		t.Fatalf("expected 1 log line, got %d", len(logs))
	}

	fields := logs[0].ContextMap()
	if fields["trace_id"] != traceID.String() {
		t.Fatalf("trace_id mismatch: %v", fields["trace_id"])
	}
	if fields["span_id"] != spanID.String() {
		t.Fatalf("span_id mismatch: %v", fields["span_id"])
	}
	if fields["request_id"] != "req-abc" {
		t.Fatalf("request_id mismatch: %v", fields["request_id"])
	}
	if fields["user_id"] != "user-42" {
		t.Fatalf("user_id mismatch: %v", fields["user_id"])
	}
	if fields["tenant_id"] != "tenant-x" {
		t.Fatalf("tenant_id mismatch: %v", fields["tenant_id"])
	}
}

