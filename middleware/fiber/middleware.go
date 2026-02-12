package obsfiber

import (
	"context"
	"errors"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	obs "github.com/64366126/Lib_Test"
	"github.com/64366126/Lib_Test/semconv"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	otelcodes "go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
	oteltrace "go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
)

type Config struct {
	Tracer             oteltrace.Tracer
	Propagator         propagation.TextMapPropagator
	RequestIDHeader    string
	EmitAccessLog      bool
	RouteNameFunc      func(c fiber.Ctx) string
	RequestIDGenerator func() string
	Skip               func(c fiber.Ctx) bool
}

func Middleware(cfg ...Config) fiber.Handler {
	c := defaultConfig()
	if len(cfg) > 0 {
		c = mergeConfig(c, cfg[0])
	}

	return func(fc fiber.Ctx) error {
		if c.Skip != nil && c.Skip(fc) {
			return fc.Next()
		}

		start := time.Now()

		ctx := fc.Context()
		if ctx == nil {
			ctx = context.Background()
		}

		ctx = c.Propagator.Extract(ctx, headerCarrier{ctx: fc})

		requestID := fc.Get(c.RequestIDHeader)
		if requestID == "" {
			requestID = c.RequestIDGenerator()
		}
		fc.Set(c.RequestIDHeader, requestID)
		ctx = semconv.WithRequestID(ctx, requestID)

		route := routeTemplate(fc)
		ctx, span := c.Tracer.Start(ctx, c.RouteNameFunc(fc), oteltrace.WithSpanKind(oteltrace.SpanKindServer))
		defer span.End()
		fc.SetContext(ctx)

		span.SetAttributes(
			attribute.String(semconv.AttrHTTPMethod, fc.Method()),
			attribute.String(semconv.AttrHTTPRoute, route),
			attribute.String(semconv.AttrHTTPTarget, fc.OriginalURL()),
			attribute.String(semconv.AttrHTTPUserAgent, fc.UserAgent()),
			attribute.String(semconv.AttrNetPeerIP, fc.IP()),
			attribute.String(semconv.AttrRequestID, requestID),
		)

		err := fc.Next()
		status := fc.Response().StatusCode()

		var fe *fiber.Error
		if errors.As(err, &fe) && fe != nil {
			status = fe.Code
		}
		if status == 0 {
			status = fiber.StatusOK
		}

		span.SetAttributes(
			attribute.Int(semconv.AttrHTTPStatusCode, status),
			attribute.Int(semconv.AttrHTTPRespSize, len(fc.Response().Body())),
			attribute.Float64(semconv.AttrRequestDuration, float64(time.Since(start).Milliseconds())),
		)

		if err != nil {
			span.RecordError(err)
			span.SetStatus(otelcodes.Error, err.Error())
		} else if status >= fiber.StatusInternalServerError {
			span.SetStatus(otelcodes.Error, "server error")
		} else {
			span.SetStatus(otelcodes.Ok, "ok")
		}

		if c.EmitAccessLog {
			obs.L(ctx).Info(
				"http request",
				zap.String("http.method", fc.Method()),
				zap.String("http.route", route),
				zap.Int("http.status_code", status),
				zap.Duration("latency", time.Since(start)),
				zap.Int("http.response.size", len(fc.Response().Body())),
				zap.String("http.user_agent", fc.UserAgent()),
			)
		}

		return err
	}
}

func defaultConfig() Config {
	return Config{
		Tracer:          obs.Tracer(),
		Propagator:      otel.GetTextMapPropagator(),
		RequestIDHeader: "X-Request-ID",
		EmitAccessLog:   true,
		RouteNameFunc: func(c fiber.Ctx) string {
			return "HTTP " + c.Method() + " " + routeTemplate(c)
		},
		RequestIDGenerator: func() string {
			return uuid.NewString()
		},
	}
}

func mergeConfig(base, override Config) Config {
	if override.Tracer != nil {
		base.Tracer = override.Tracer
	}
	if override.Propagator != nil {
		base.Propagator = override.Propagator
	}
	if override.RequestIDHeader != "" {
		base.RequestIDHeader = override.RequestIDHeader
	}
	base.EmitAccessLog = override.EmitAccessLog
	if override.RouteNameFunc != nil {
		base.RouteNameFunc = override.RouteNameFunc
	}
	if override.RequestIDGenerator != nil {
		base.RequestIDGenerator = override.RequestIDGenerator
	}
	if override.Skip != nil {
		base.Skip = override.Skip
	}
	return base
}

func routeTemplate(c fiber.Ctx) string {
	if path := c.FullPath(); path != "" {
		return path
	}
	route := c.Route()
	if route != nil && route.Path != "" {
		return route.Path
	}
	return c.Path()
}

type headerCarrier struct {
	ctx fiber.Ctx
}

func (h headerCarrier) Get(key string) string {
	return h.ctx.Get(key)
}

func (h headerCarrier) Set(key, val string) {
	h.ctx.Set(key, val)
}

func (h headerCarrier) Keys() []string {
	headers := h.ctx.GetReqHeaders()
	keys := make([]string, 0, len(headers))
	for key := range headers {
		keys = append(keys, key)
	}
	return keys
}

