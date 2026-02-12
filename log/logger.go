package log

import (
	"context"
	"fmt"
	"strings"

	"github.com/64366126/Lib_Test/config"
	"github.com/64366126/Lib_Test/semconv"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func New(cfg config.Config) (*zap.Logger, error) {
	cfg = cfg.WithDefaults()

	var zcfg zap.Config
	if cfg.LogFormat == "console" {
		zcfg = zap.NewDevelopmentConfig()
		zcfg.Encoding = "console"
	} else {
		zcfg = zap.NewProductionConfig()
		zcfg.Encoding = "json"
	}

	level, err := zapcore.ParseLevel(cfg.LogLevel)
	if err != nil {
		return nil, fmt.Errorf("parse LOG_LEVEL: %w", err)
	}

	zcfg.Level = zap.NewAtomicLevelAt(level)
	zcfg.OutputPaths = []string{"stdout"}
	zcfg.ErrorOutputPaths = []string{"stderr"}
	zcfg.EncoderConfig.TimeKey = "ts"
	zcfg.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder

	logger, err := zcfg.Build(zap.AddCaller(), zap.AddStacktrace(zapcore.ErrorLevel))
	if err != nil {
		return nil, fmt.Errorf("build logger: %w", err)
	}

	baseFields := []zap.Field{
		zap.String(semconv.FieldService, cfg.ServiceName),
		zap.String(semconv.FieldEnvironment, cfg.Environment),
		zap.String(semconv.FieldVersion, cfg.ServiceVersion),
		zap.String(semconv.FieldRegion, cfg.Region),
		zap.String(semconv.FieldBackend, cfg.Backend),
	}

	return logger.With(baseFields...), nil
}

func WithContext(base *zap.Logger, ctx context.Context) *zap.Logger {
	if base == nil {
		base = zap.NewNop()
	}
	fields := FieldsFromContext(ctx)
	if len(fields) == 0 {
		return base
	}
	return base.With(fields...)
}

func FieldsFromContext(ctx context.Context) []zap.Field {
	if ctx == nil {
		return nil
	}

	fields := make([]zap.Field, 0, 5)

	spanCtx := trace.SpanContextFromContext(ctx)
	if spanCtx.IsValid() {
		fields = append(fields,
			zap.String(semconv.FieldTraceID, spanCtx.TraceID().String()),
			zap.String(semconv.FieldSpanID, spanCtx.SpanID().String()),
		)
	}

	if rid, ok := semconv.RequestIDFromContext(ctx); ok {
		fields = append(fields, zap.String(semconv.FieldRequestID, rid))
	}
	if uid, ok := semconv.UserIDFromContext(ctx); ok {
		fields = append(fields, zap.String(semconv.FieldUserID, uid))
	}
	if tid, ok := semconv.TenantIDFromContext(ctx); ok {
		fields = append(fields, zap.String(semconv.FieldTenantID, tid))
	}

	return fields
}

func Sync(logger *zap.Logger) error {
	if logger == nil {
		return nil
	}
	err := logger.Sync()
	if err == nil {
		return nil
	}
	// stdout/stderr on some platforms may return "invalid argument" on Sync().
	msg := strings.ToLower(err.Error())
	if strings.Contains(msg, "invalid argument") {
		return nil
	}
	return err
}

