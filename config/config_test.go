package config

import "testing"

func TestLoadFromEnv(t *testing.T) {
	t.Setenv("SERVICE_NAME", "billing-api")
	t.Setenv("SERVICE_VERSION", "1.2.3")
	t.Setenv("ENVIRONMENT", "prod")
	t.Setenv("REGION", "ap-southeast-1")
	t.Setenv("OBS_BACKEND", "grafana")
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "otel-collector:4317")
	t.Setenv("OTEL_EXPORTER_OTLP_PROTOCOL", "grpc")
	t.Setenv("OTEL_EXPORTER_OTLP_INSECURE", "true")
	t.Setenv("TRACE_SAMPLE_RATIO", "0.25")
	t.Setenv("LOG_LEVEL", "debug")
	t.Setenv("LOG_FORMAT", "json")
	t.Setenv("OBS_EMIT_ACCESS_LOG", "false")
	t.Setenv("OBS_REQUEST_ID_HEADER", "X-Correlation-ID")
	t.Setenv("OBS_USER_ID_HEADER", "X-User")
	t.Setenv("OBS_TENANT_ID_HEADER", "X-Tenant")
	t.Setenv("OTEL_RESOURCE_ATTRIBUTES", "team=payments,tenant=shared")

	cfg, err := LoadFromEnv()
	if err != nil {
		t.Fatalf("LoadFromEnv returned error: %v", err)
	}

	if cfg.ServiceName != "billing-api" {
		t.Fatalf("unexpected ServiceName: %s", cfg.ServiceName)
	}
	if cfg.TraceSampleRatio != 0.25 {
		t.Fatalf("unexpected TraceSampleRatio: %v", cfg.TraceSampleRatio)
	}
	if cfg.EmitAccessLog {
		t.Fatal("expected EmitAccessLog=false")
	}
	if cfg.RequestIDHeader != "X-Correlation-ID" {
		t.Fatalf("unexpected RequestIDHeader: %s", cfg.RequestIDHeader)
	}
	if cfg.UserIDHeader != "X-User" {
		t.Fatalf("unexpected UserIDHeader: %s", cfg.UserIDHeader)
	}
	if cfg.TenantIDHeader != "X-Tenant" {
		t.Fatalf("unexpected TenantIDHeader: %s", cfg.TenantIDHeader)
	}
	if got := cfg.ResourceAttributes["team"]; got != "payments" {
		t.Fatalf("unexpected resource attr team: %s", got)
	}
}

func TestLoadFromEnvInvalidRatio(t *testing.T) {
	t.Setenv("TRACE_SAMPLE_RATIO", "not-a-number")

	_, err := LoadFromEnv()
	if err == nil {
		t.Fatal("expected error")
	}
}
