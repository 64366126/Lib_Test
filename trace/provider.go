package trace

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/64366126/Lib_Test/config"
	"github.com/64366126/Lib_Test/semconv"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

func NewProvider(ctx context.Context, cfg config.Config) (*sdktrace.TracerProvider, error) {
	cfg = cfg.WithDefaults()
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	exporter, err := newExporter(ctx, cfg)
	if err != nil {
		return nil, err
	}

	resource, err := newResource(ctx, cfg)
	if err != nil {
		return nil, err
	}

	return sdktrace.NewTracerProvider(
		sdktrace.WithSampler(newSampler(cfg)),
		sdktrace.WithResource(resource),
		sdktrace.WithBatcher(exporter),
	), nil
}

func NewPropagator() propagation.TextMapPropagator {
	return propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	)
}

func newSampler(cfg config.Config) sdktrace.Sampler {
	switch {
	case cfg.TraceSampleRatio <= 0:
		return sdktrace.ParentBased(sdktrace.NeverSample())
	case cfg.TraceSampleRatio >= 1:
		return sdktrace.ParentBased(sdktrace.AlwaysSample())
	default:
		return sdktrace.ParentBased(sdktrace.TraceIDRatioBased(cfg.TraceSampleRatio))
	}
}

func newExporter(ctx context.Context, cfg config.Config) (sdktrace.SpanExporter, error) {
	protocol := normalizeProtocol(cfg.OTLPProtocol)
	endpoint := strings.TrimSpace(cfg.OTLPEndpoint)
	if endpoint == "" {
		return nil, fmt.Errorf("empty OTLP endpoint")
	}

	useURL := strings.Contains(endpoint, "://")

	switch protocol {
	case "http":
		opts := []otlptracehttp.Option{}
		if useURL {
			opts = append(opts, otlptracehttp.WithEndpointURL(endpoint))
		} else {
			opts = append(opts, otlptracehttp.WithEndpoint(endpoint))
		}
		if cfg.OTLPInsecure {
			opts = append(opts, otlptracehttp.WithInsecure())
		}
		return otlptracehttp.New(ctx, opts...)
	default:
		opts := []otlptracegrpc.Option{}
		if useURL {
			opts = append(opts, otlptracegrpc.WithEndpointURL(endpoint))
		} else {
			opts = append(opts, otlptracegrpc.WithEndpoint(endpoint))
		}
		if cfg.OTLPInsecure {
			opts = append(opts, otlptracegrpc.WithInsecure())
		}
		return otlptracegrpc.New(ctx, opts...)
	}
}

func newResource(ctx context.Context, cfg config.Config) (*resource.Resource, error) {
	attrs := []attribute.KeyValue{
		attribute.String(semconv.AttrServiceName, cfg.ServiceName),
		attribute.String(semconv.AttrServiceVersion, cfg.ServiceVersion),
		attribute.String(semconv.AttrDeploymentEnv, cfg.Environment),
		attribute.String(semconv.AttrCloudRegion, cfg.Region),
		attribute.String(semconv.AttrOBSBackend, cfg.Backend),
	}

	keys := make([]string, 0, len(cfg.ResourceAttributes))
	for key := range cfg.ResourceAttributes {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		value := cfg.ResourceAttributes[key]
		if key == "" || value == "" {
			continue
		}
		attrs = append(attrs, attribute.String(key, value))
	}

	return resource.New(
		ctx,
		resource.WithFromEnv(),
		resource.WithProcess(),
		resource.WithHost(),
		resource.WithTelemetrySDK(),
		resource.WithAttributes(attrs...),
	)
}

func normalizeProtocol(protocol string) string {
	switch strings.ToLower(strings.TrimSpace(protocol)) {
	case "http", "http/protobuf", "otlphttp":
		return "http"
	default:
		return "grpc"
	}
}

