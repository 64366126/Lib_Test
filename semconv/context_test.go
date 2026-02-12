package semconv

import (
	"context"
	"testing"
)

func TestRequestUserTenantContext(t *testing.T) {
	ctx := context.Background()
	ctx = WithRequestID(ctx, "req-1")
	ctx = WithUserID(ctx, "u-99")
	ctx = WithTenantID(ctx, "t-7")

	if got, ok := RequestIDFromContext(ctx); !ok || got != "req-1" {
		t.Fatalf("unexpected request id: %q, %v", got, ok)
	}
	if got, ok := UserIDFromContext(ctx); !ok || got != "u-99" {
		t.Fatalf("unexpected user id: %q, %v", got, ok)
	}
	if got, ok := TenantIDFromContext(ctx); !ok || got != "t-7" {
		t.Fatalf("unexpected tenant id: %q, %v", got, ok)
	}
}
