package obs

import (
	"context"
	"sync"

	"github.com/64366126/Lib_Test/config"
	obslog "github.com/64366126/Lib_Test/log"
	"github.com/64366126/Lib_Test/semconv"
	obstrace "github.com/64366126/Lib_Test/trace"
	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	oteltrace "go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
)

type Config = config.Config

type runtimeState struct {
	logger   *zap.Logger
	tracer   oteltrace.Tracer
	provider *sdktrace.TracerProvider
}

var (
	stateMu sync.RWMutex
	state   = runtimeState{
		logger: zap.NewNop(),
		tracer: otel.Tracer("obs"),
	}
)

func DefaultConfig() Config {
	return config.Default()
}

func LoadConfigFromEnv() (Config, error) {
	return config.LoadFromEnv()
}

func InitFromEnv(ctx context.Context) (func(context.Context) error, error) {
	cfg, err := config.LoadFromEnv()
	if err != nil {
		return nil, err
	}
	return Init(ctx, cfg)
}

func Init(ctx context.Context, cfg Config) (func(context.Context) error, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	cfg = cfg.WithDefaults()
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	logger, err := obslog.New(cfg)
	if err != nil {
		return nil, err
	}

	provider, err := obstrace.NewProvider(ctx, cfg)
	if err != nil {
		_ = obslog.Sync(logger)
		return nil, err
	}

	otel.SetTextMapPropagator(obstrace.NewPropagator())
	otel.SetTracerProvider(provider)
	newTracer := otel.Tracer("obs/" + cfg.ServiceName)

	stateMu.Lock()
	prev := state
	state = runtimeState{
		logger:   logger,
		tracer:   newTracer,
		provider: provider,
	}
	stateMu.Unlock()

	if prev.provider != nil {
		_ = prev.provider.Shutdown(ctx)
	}
	_ = obslog.Sync(prev.logger)

	var once sync.Once
	shutdown := func(shutdownCtx context.Context) error {
		if shutdownCtx == nil {
			shutdownCtx = context.Background()
		}

		var shutdownErr error
		once.Do(func() {
			if err := provider.Shutdown(shutdownCtx); err != nil {
				shutdownErr = err
			}
			if err := obslog.Sync(logger); err != nil && shutdownErr == nil {
				shutdownErr = err
			}

			stateMu.Lock()
			if state.provider == provider {
				state = runtimeState{
					logger: zap.NewNop(),
					tracer: otel.Tracer("obs"),
				}
			}
			stateMu.Unlock()
		})

		return shutdownErr
	}

	return shutdown, nil
}

func L(ctx context.Context) *zap.Logger {
	stateMu.RLock()
	logger := state.logger
	stateMu.RUnlock()
	return obslog.WithContext(logger, ctx)
}

func Tracer() oteltrace.Tracer {
	stateMu.RLock()
	tracer := state.tracer
	stateMu.RUnlock()
	return tracer
}

func WithRequestID(ctx context.Context, requestID string) context.Context {
	return semconv.WithRequestID(ctx, requestID)
}

func RequestIDFromContext(ctx context.Context) (string, bool) {
	return semconv.RequestIDFromContext(ctx)
}

func WithUserID(ctx context.Context, userID string) context.Context {
	return semconv.WithUserID(ctx, userID)
}

func UserIDFromContext(ctx context.Context) (string, bool) {
	return semconv.UserIDFromContext(ctx)
}

func WithTenantID(ctx context.Context, tenantID string) context.Context {
	return semconv.WithTenantID(ctx, tenantID)
}

func TenantIDFromContext(ctx context.Context) (string, bool) {
	return semconv.TenantIDFromContext(ctx)
}

