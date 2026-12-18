package main

import (
	"fmt"
	"time"

	"github.com/labstack/echo/v4"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
)

func httpTelemetryMiddleware(instName string) echo.MiddlewareFunc {
	meter := otel.Meter(instName)
	tracer := otel.Tracer(instName)

	reqCounter, err := meter.Int64Counter(
		"http.server.requests",
		metric.WithDescription("Total de peticiones HTTP recibidas"),
	)
	if err != nil {
		panic(fmt.Errorf("error creando contador http.server.requests: %w", err))
	}

	reqDuration, err := meter.Float64Histogram(
		"http.server.duration.ms",
		metric.WithDescription("Duración de peticiones HTTP en milisegundos"),
		metric.WithUnit("ms"),
	)
	if err != nil {
		panic(fmt.Errorf("error creando histograma http.server.duration.ms: %w", err))
	}

	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			start := time.Now()
			req := c.Request()

			route := c.Path()
			if route == "" {
				route = "unmatched"
			}
			spanName := req.Method + " " + route

			ctx, span := tracer.Start(
				req.Context(),
				spanName,
				trace.WithSpanKind(trace.SpanKindServer),
				trace.WithAttributes(
					attribute.String("http.request.method", req.Method),
					attribute.String("http.route", route),
					attribute.String("url.path", req.URL.Path),
				),
			)
			defer span.End()

			c.SetRequest(req.WithContext(ctx))

			err := next(c)
			if err != nil {
				c.Error(err)
			}

			elapsedMs := float64(time.Since(start).Microseconds()) / 1000.0
			status := c.Response().Status

			span.SetAttributes(attribute.Int("http.response.status_code", status))
			if status >= 500 || err != nil {
				span.SetStatus(codes.Error, fmt.Sprintf("HTTP %d", status))
				if err != nil {
					span.RecordError(err)
				}
			} else {
				span.SetStatus(codes.Ok, "")
			}

			metricAttrs := metric.WithAttributes(
				attribute.String("http.method", req.Method),
				attribute.String("http.route", route),
				attribute.Int("http.status_code", status),
			)
			reqCounter.Add(ctx, 1, metricAttrs)
			reqDuration.Record(ctx, elapsedMs, metricAttrs)

			return nil
		}
	}
}