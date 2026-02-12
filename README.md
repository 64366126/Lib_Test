# OBS SDK (Go) - Common Log/Trace Toolkit for Fiber v3

Common library for organization-wide observability in Go services.

> Module path is set to `github.com/64366126/Lib_Test`.

## Goals

- One SDK API for all teams: `obs.Init`, `obs.L(ctx)`, `obs.Tracer()`
- Standard structured logs (JSON) with `trace_id`, `span_id`, `request_id`
- Standard tracing via OpenTelemetry
- Fiber v3 middleware with request correlation + span lifecycle
- Vendor-neutral app code: app sends OTLP to OpenTelemetry Collector, collector routes to Datadog/ELK/Grafana

## Package Layout

- `obs.go`: public facade (`Init`, `InitFromEnv`, `L`, `Tracer`)
- `config`: env-driven config + defaults
- `log`: zap logger + context enrichment
- `trace`: OTel tracer provider + OTLP exporter + sampler
- `semconv`: common keys and context helpers
- `middleware/fiber`: Fiber v3 middleware
- `deploy/collector`: collector profiles per backend
- `examples/fiber-app`: runnable sample service

## Quick Start

```bash
go run ./examples/fiber-app
```

Then hit:

- `GET http://localhost:8080/ping`
- `GET http://localhost:8080/users/123`
- `GET http://localhost:8080/context`

## 1-Minute Demo (Clear Result)

Start app:

```bash
go run ./examples/fiber-app
```

Call endpoint with identity headers:

```bash
curl -H "X-User-ID:u-42" -H "X-Tenant-ID:t-acme" http://localhost:8080/context
```

Expected response shape:

```json
{
  "trace_id": "...",
  "span_id": "...",
  "request_id": "...",
  "user_id": "u-42",
  "tenant_id": "t-acme"
}
```

This proves one request is correlated across:
- trace (`trace_id`, `span_id`)
- logs (`obs.L(ctx)` auto inject)
- request (`request_id`)
- business identity (`user_id`, `tenant_id`)

## Basic Usage in Service

```go
ctx := context.Background()

cfg, err := obs.LoadConfigFromEnv()
if err != nil { panic(err) }

shutdown, err := obs.Init(ctx, cfg)
if err != nil { panic(err) }
defer shutdown(context.Background())

app := fiber.New()
app.Use(obsfiber.Middleware(obsfiber.Config{
    EmitAccessLog:   cfg.EmitAccessLog,
    RequestIDHeader: cfg.RequestIDHeader,
    UserIDHeader:    cfg.UserIDHeader,
    TenantIDHeader:  cfg.TenantIDHeader,
}))
```

Handler pattern:

```go
app.Get("/health", func(c fiber.Ctx) error {
    ctx := c.Context()
    obs.L(ctx).Info("health check")
    _, span := obs.Tracer().Start(ctx, "health.logic")
    defer span.End()
    return c.SendStatus(fiber.StatusOK)
})
```

Get all correlation IDs from context:

```go
corr := obs.CorrelationFromContext(ctx)
```

## Environment Variables

- `SERVICE_NAME` (default: `unknown-service`)
- `SERVICE_VERSION` (default: `dev`)
- `ENVIRONMENT` (default: `dev`)
- `REGION` (default: `global`)
- `OBS_BACKEND` (`auto|datadog|elk|grafana|multi`, default: `auto`)
- `OTEL_EXPORTER_OTLP_ENDPOINT` (default: `localhost:4317`)
- `OTEL_EXPORTER_OTLP_PROTOCOL` (`grpc|http`, default: `grpc`)
- `OTEL_EXPORTER_OTLP_INSECURE` (`true|false`, default: `true`)
- `TRACE_SAMPLE_RATIO` (`0..1`, default: `1.0`)
- `LOG_LEVEL` (`debug|info|warn|error`, default: `info`)
- `LOG_FORMAT` (`json|console`, default: `json`)
- `OBS_EMIT_ACCESS_LOG` (`true|false`, default: `true`)
- `OBS_REQUEST_ID_HEADER` (default: `X-Request-ID`)
- `OBS_USER_ID_HEADER` (default: `X-User-ID`)
- `OBS_TENANT_ID_HEADER` (default: `X-Tenant-ID`)
- `OTEL_RESOURCE_ATTRIBUTES` (e.g. `team=payments,tenant=shared`)

## Backend Selection Strategy

Application code is always the same. It only sends OTLP to Collector.
Select backend by running the matching collector profile:

- `deploy/collector/collector-datadog.yaml`
- `deploy/collector/collector-elk.yaml`
- `deploy/collector/collector-grafana.yaml`
- `deploy/collector/collector-multi.yaml`

This keeps app code vendor-neutral and lets platform team change destination without rebuilding services.
