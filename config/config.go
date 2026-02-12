package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const (
	defaultServiceName    = "unknown-service"
	defaultServiceVersion = "dev"
	defaultEnvironment    = "dev"
	defaultRegion         = "global"
	defaultOTLPEndpoint   = "localhost:4317"
	defaultOTLPProtocol   = "grpc"
	defaultLogLevel       = "info"
	defaultLogFormat      = "json"
	defaultRequestID      = "X-Request-ID"
	defaultUserIDHeader   = "X-User-ID"
	defaultTenantIDHeader = "X-Tenant-ID"
	defaultBackend        = "auto"
)

// Config is shared across logging, tracing and middleware packages.
// The app should send OTLP to an OpenTelemetry Collector, and the collector
// is responsible for routing data to Datadog/ELK/Grafana.
type Config struct {
	ServiceName    string
	ServiceVersion string
	Environment    string
	Region         string
	Backend        string

	OTLPEndpoint string
	OTLPProtocol string
	OTLPInsecure bool

	TraceSampleRatio float64

	LogLevel  string
	LogFormat string

	EmitAccessLog   bool
	RequestIDHeader string
	UserIDHeader    string
	TenantIDHeader  string

	ResourceAttributes map[string]string
}

// Default returns a sane baseline for local development.
func Default() Config {
	return Config{
		ServiceName:        defaultServiceName,
		ServiceVersion:     defaultServiceVersion,
		Environment:        defaultEnvironment,
		Region:             defaultRegion,
		Backend:            defaultBackend,
		OTLPEndpoint:       defaultOTLPEndpoint,
		OTLPProtocol:       defaultOTLPProtocol,
		OTLPInsecure:       true,
		TraceSampleRatio:   1.0,
		LogLevel:           defaultLogLevel,
		LogFormat:          defaultLogFormat,
		EmitAccessLog:      true,
		RequestIDHeader:    defaultRequestID,
		UserIDHeader:       defaultUserIDHeader,
		TenantIDHeader:     defaultTenantIDHeader,
		ResourceAttributes: map[string]string{},
	}
}

// LoadFromEnv reads runtime configuration from environment variables.
func LoadFromEnv() (Config, error) {
	cfg := Default()

	if v, ok := os.LookupEnv("SERVICE_NAME"); ok {
		cfg.ServiceName = v
	}
	if v, ok := os.LookupEnv("SERVICE_VERSION"); ok {
		cfg.ServiceVersion = v
	}
	if v, ok := os.LookupEnv("ENVIRONMENT"); ok {
		cfg.Environment = v
	}
	if v, ok := os.LookupEnv("REGION"); ok {
		cfg.Region = v
	}
	if v, ok := os.LookupEnv("OBS_BACKEND"); ok {
		cfg.Backend = v
	}

	if v, ok := os.LookupEnv("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT"); ok && strings.TrimSpace(v) != "" {
		cfg.OTLPEndpoint = v
	} else if v, ok := os.LookupEnv("OTEL_EXPORTER_OTLP_ENDPOINT"); ok {
		cfg.OTLPEndpoint = v
	}
	if v, ok := os.LookupEnv("OTEL_EXPORTER_OTLP_PROTOCOL"); ok {
		cfg.OTLPProtocol = v
	}
	if v, ok := os.LookupEnv("OTEL_EXPORTER_OTLP_INSECURE"); ok {
		b, err := strconv.ParseBool(strings.TrimSpace(v))
		if err != nil {
			return cfg, fmt.Errorf("OTEL_EXPORTER_OTLP_INSECURE: %w", err)
		}
		cfg.OTLPInsecure = b
	}

	if v, ok := os.LookupEnv("TRACE_SAMPLE_RATIO"); ok {
		f, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
		if err != nil {
			return cfg, fmt.Errorf("TRACE_SAMPLE_RATIO: %w", err)
		}
		cfg.TraceSampleRatio = f
	} else if v, ok := os.LookupEnv("OTEL_TRACES_SAMPLER_ARG"); ok {
		f, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
		if err != nil {
			return cfg, fmt.Errorf("OTEL_TRACES_SAMPLER_ARG: %w", err)
		}
		cfg.TraceSampleRatio = f
	}

	if v, ok := os.LookupEnv("LOG_LEVEL"); ok {
		cfg.LogLevel = v
	}
	if v, ok := os.LookupEnv("LOG_FORMAT"); ok {
		cfg.LogFormat = v
	}
	if v, ok := os.LookupEnv("OBS_EMIT_ACCESS_LOG"); ok {
		b, err := strconv.ParseBool(strings.TrimSpace(v))
		if err != nil {
			return cfg, fmt.Errorf("OBS_EMIT_ACCESS_LOG: %w", err)
		}
		cfg.EmitAccessLog = b
	}
	if v, ok := os.LookupEnv("OBS_REQUEST_ID_HEADER"); ok {
		cfg.RequestIDHeader = v
	}
	if v, ok := os.LookupEnv("OBS_USER_ID_HEADER"); ok {
		cfg.UserIDHeader = v
	}
	if v, ok := os.LookupEnv("OBS_TENANT_ID_HEADER"); ok {
		cfg.TenantIDHeader = v
	}

	resourceAttrs := map[string]string{}
	if v, ok := os.LookupEnv("OTEL_RESOURCE_ATTRIBUTES"); ok {
		resourceAttrs = parseResourceAttributes(v)
	}
	if v, ok := os.LookupEnv("OBS_RESOURCE_ATTRIBUTES"); ok {
		for k, val := range parseResourceAttributes(v) {
			resourceAttrs[k] = val
		}
	}
	cfg.ResourceAttributes = resourceAttrs

	cfg = cfg.WithDefaults()
	return cfg, cfg.Validate()
}

// WithDefaults normalizes optional string fields while preserving explicit bool/number values.
func (c Config) WithDefaults() Config {
	if strings.TrimSpace(c.ServiceName) == "" {
		c.ServiceName = defaultServiceName
	}
	if strings.TrimSpace(c.ServiceVersion) == "" {
		c.ServiceVersion = defaultServiceVersion
	}
	if strings.TrimSpace(c.Environment) == "" {
		c.Environment = defaultEnvironment
	}
	if strings.TrimSpace(c.Region) == "" {
		c.Region = defaultRegion
	}
	if strings.TrimSpace(c.Backend) == "" {
		c.Backend = defaultBackend
	}
	if strings.TrimSpace(c.OTLPEndpoint) == "" {
		c.OTLPEndpoint = defaultOTLPEndpoint
	}
	if strings.TrimSpace(c.OTLPProtocol) == "" {
		c.OTLPProtocol = defaultOTLPProtocol
	}
	if strings.TrimSpace(c.LogLevel) == "" {
		c.LogLevel = defaultLogLevel
	}
	if strings.TrimSpace(c.LogFormat) == "" {
		c.LogFormat = defaultLogFormat
	}
	if strings.TrimSpace(c.RequestIDHeader) == "" {
		c.RequestIDHeader = defaultRequestID
	}
	if strings.TrimSpace(c.UserIDHeader) == "" {
		c.UserIDHeader = defaultUserIDHeader
	}
	if strings.TrimSpace(c.TenantIDHeader) == "" {
		c.TenantIDHeader = defaultTenantIDHeader
	}
	if c.ResourceAttributes == nil {
		c.ResourceAttributes = map[string]string{}
	}

	c.OTLPProtocol = strings.ToLower(strings.TrimSpace(c.OTLPProtocol))
	c.LogLevel = strings.ToLower(strings.TrimSpace(c.LogLevel))
	c.LogFormat = strings.ToLower(strings.TrimSpace(c.LogFormat))
	c.Backend = strings.ToLower(strings.TrimSpace(c.Backend))

	return c
}

// Validate checks values that can break runtime setup.
func (c Config) Validate() error {
	if strings.TrimSpace(c.ServiceName) == "" {
		return errors.New("service_name cannot be empty")
	}
	switch c.OTLPProtocol {
	case "grpc", "http", "http/protobuf":
	default:
		return fmt.Errorf("unsupported OTLP protocol %q; supported: grpc, http", c.OTLPProtocol)
	}
	switch c.LogFormat {
	case "json", "console":
	default:
		return fmt.Errorf("unsupported LOG_FORMAT %q; supported: json, console", c.LogFormat)
	}
	switch c.Backend {
	case "auto", "datadog", "elk", "grafana", "multi":
	default:
		return fmt.Errorf("unsupported OBS_BACKEND %q; supported: auto, datadog, elk, grafana, multi", c.Backend)
	}
	if c.TraceSampleRatio < 0 || c.TraceSampleRatio > 1 {
		return fmt.Errorf("TRACE_SAMPLE_RATIO must be in range [0..1], got %v", c.TraceSampleRatio)
	}
	return nil
}

func parseResourceAttributes(raw string) map[string]string {
	out := map[string]string{}
	for _, pair := range strings.Split(raw, ",") {
		pair = strings.TrimSpace(pair)
		if pair == "" {
			continue
		}
		kv := strings.SplitN(pair, "=", 2)
		if len(kv) != 2 {
			continue
		}
		key := strings.TrimSpace(kv[0])
		val := strings.TrimSpace(kv[1])
		if key == "" || val == "" {
			continue
		}
		out[key] = val
	}
	return out
}
