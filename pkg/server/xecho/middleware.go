package xecho

import (
	"fmt"
	"net/http"
	"runtime"
	"time"

	"github.com/5idu/pilot/pkg/xlog"
	"github.com/5idu/pilot/pkg/xmetric"
	"github.com/5idu/pilot/pkg/xtrace"

	"github.com/labstack/echo/v4"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/propagation"
	semconv "go.opentelemetry.io/otel/semconv/v1.12.0"
	"go.opentelemetry.io/otel/trace"
)

func extractRequestID(c echo.Context) string {
	return xtrace.TraceIDFromContext(c.Request().Context())
}

// RecoverMiddleware ...
func recoverMiddleware(logger *xlog.Logger, slowQueryThresholdInMilli int64) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(ctx echo.Context) (err error) {
			var beg = time.Now()

			defer func() {
				fields := make([]xlog.Field, 0, 6)
				requestID := extractRequestID(ctx)
				if requestID != "" {
					fields = append(fields, xlog.String("request_id", extractRequestID(ctx)))
				}
				fields = append(fields, xlog.String("method", ctx.Request().Method))
				fields = append(fields, xlog.String("path", ctx.Request().URL.Path))
				fields = append(fields, xlog.String("host", ctx.Request().Host))
				fields = append(fields, xlog.Int64("latency", time.Since(beg).Milliseconds()))
				extra := map[string]interface{}{
					"code": ctx.Response().Status,
				}
				if rec := recover(); rec != nil {
					switch rec := rec.(type) {
					case error:
						err = rec
					default:
						err = fmt.Errorf("%v", rec)
					}
					extra["stack"] = getCurrentGoroutineStack()
				}
				if slowQueryThresholdInMilli > 0 {
					if cost := int64(time.Since(beg)) / 1e6; cost > slowQueryThresholdInMilli {
						extra["slow"] = cost
					}
				}
				fields = append(fields, xlog.FieldExtra(extra))
				if err != nil {
					logger.Error(err.Error(), fields...)
					return
				}
				logger.Info("access", fields...)
			}()

			return next(ctx)
		}
	}
}

// getCurrentGoroutineStack 获取当前Goroutine的调用栈，便于排查panic异常
func getCurrentGoroutineStack() string {
	buf := make([]byte, 4096)
	length := runtime.Stack(buf, true)
	return string(buf[:length])
}

func traceServerInterceptor() echo.MiddlewareFunc {
	tracer := xtrace.NewTracer(trace.SpanKindServer)
	attrs := []attribute.KeyValue{
		semconv.HTTPServerNameKey.String("xecho"),
	}

	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) (err error) {
			ctx, span := tracer.Start(c.Request().Context(), c.Path(), propagation.HeaderCarrier(c.Request().Header), trace.WithAttributes(attrs...))
			span.SetAttributes(
				semconv.HTTPServerAttributesFromHTTPRequest("", c.Request().URL.Path, c.Request())...)

			c.SetRequest(c.Request().WithContext(ctx))
			defer span.End()
			return next(c)
		}
	}
}

func metricServerInterceptor() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) (err error) {
			beg := time.Now()
			err = next(c)
			method := c.Request().Method
			path := c.Path()
			peer := c.RealIP()
			xmetric.EchoServerDuration.Record(c.Request().Context(), time.Since(beg),
				attribute.String("method", method),
				attribute.String("path", path),
				attribute.String("peer", peer),
				attribute.String("status", http.StatusText(c.Response().Status)),
			)
			return err
		}
	}
}
