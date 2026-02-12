package obsfiber

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	obs "github.com/64366126/Lib_Test"
	"github.com/gofiber/fiber/v3"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

func TestMiddlewareInjectsCorrelationFromHeaders(t *testing.T) {
	tp := sdktrace.NewTracerProvider()
	t.Cleanup(func() {
		_ = tp.Shutdown(context.Background())
	})

	app := fiber.New()
	routeNameInput := ""

	app.Use(Middleware(Config{
		Tracer: tp.Tracer("test"),
		RouteNameFunc: func(c fiber.Ctx) string {
			routeNameInput = c.FullPath()
			return "HTTP " + c.Method() + " " + c.FullPath()
		},
		RequestIDGenerator: func() string { return "req-fixed" },
		EmitAccessLog:      false,
	}))

	app.Get("/ping", func(c fiber.Ctx) error {
		return c.JSON(obs.CorrelationFromContext(c.Context()))
	})

	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	req.Header.Set("X-User-ID", "u-1")
	req.Header.Set("X-Tenant-ID", "t-1")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	defer resp.Body.Close()

	if got := resp.Header.Get("X-Request-ID"); got != "req-fixed" {
		t.Fatalf("unexpected X-Request-ID: %s", got)
	}
	if routeNameInput != "/ping" {
		t.Fatalf("routeNameFunc expected /ping, got %q", routeNameInput)
	}

	var corr obs.Correlation
	if err := json.NewDecoder(resp.Body).Decode(&corr); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if corr.RequestID != "req-fixed" {
		t.Fatalf("request_id mismatch: %s", corr.RequestID)
	}
	if corr.UserID != "u-1" {
		t.Fatalf("user_id mismatch: %s", corr.UserID)
	}
	if corr.TenantID != "t-1" {
		t.Fatalf("tenant_id mismatch: %s", corr.TenantID)
	}
	if corr.TraceID == "" || corr.SpanID == "" {
		t.Fatalf("trace correlation not set: %+v", corr)
	}
}

func TestMiddlewareSupportsCustomIdentityHeaders(t *testing.T) {
	tp := sdktrace.NewTracerProvider()
	t.Cleanup(func() {
		_ = tp.Shutdown(context.Background())
	})

	app := fiber.New()
	app.Use(Middleware(Config{
		Tracer:             tp.Tracer("test"),
		RequestIDGenerator: func() string { return "req-custom" },
		UserIDHeader:       "X-UID",
		TenantIDHeader:     "X-TID",
		EmitAccessLog:      false,
	}))

	app.Get("/context", func(c fiber.Ctx) error {
		return c.JSON(obs.CorrelationFromContext(c.Context()))
	})

	req := httptest.NewRequest(http.MethodGet, "/context", nil)
	req.Header.Set("X-UID", "u-999")
	req.Header.Set("X-TID", "t-999")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	defer resp.Body.Close()

	var corr obs.Correlation
	if err := json.NewDecoder(resp.Body).Decode(&corr); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if corr.RequestID != "req-custom" {
		t.Fatalf("request_id mismatch: %s", corr.RequestID)
	}
	if corr.UserID != "u-999" {
		t.Fatalf("user_id mismatch: %s", corr.UserID)
	}
	if corr.TenantID != "t-999" {
		t.Fatalf("tenant_id mismatch: %s", corr.TenantID)
	}
}
