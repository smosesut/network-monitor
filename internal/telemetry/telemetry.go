package telemetry

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"network-monitor/internal/config"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/exporters/stdout/stdoutlog"
	"go.opentelemetry.io/otel/exporters/stdout/stdoutmetric"
	"go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/log"
	"go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/trace"
)

func Init(ctx context.Context, cfg config.TelemetryConfig) (func(context.Context) error, error) {
	var shutdownFuncs []func(context.Context) error
	var err error
	// calls cleanup functions and returns any errors
	shutdown := func(ctx context.Context) error {
		for _, fn := range shutdownFuncs {
			err = errors.Join(err, fn(ctx))
		}
		shutdownFuncs = nil
		return err
	}
	// calls shutdown for cleanup and returns any errors
	handleErr := func(in error) {
		err = errors.Join(in, shutdown((ctx)))
	}
	propagator := propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	)
	otel.SetTextMapPropagator(propagator)
	// setup tracer provider
	//tp, err := newStdOutTracerProvider(cfg.TraceTimeout)
	//if err != nil {
	//	handleErr(err)
	//	return shutdown, err
	//}
	//shutdownFuncs = append(shutdownFuncs, tp.Shutdown)
	//otel.SetTracerProvider(tp)
	// setup meter provider
	mp, err := newOTLPMetricProvider(ctx, cfg)
	if err != nil {
		handleErr(err)
		return shutdown, err
	}
	shutdownFuncs = append(shutdownFuncs, mp.Shutdown)
	otel.SetMeterProvider(mp)
	// setup logger provider
	//lp, err := newStdOutLoggerProvider()
	//if err != nil {
	//	handleErr(err)
	//	return shutdown, err
	//}
	//shutdownFuncs = append(shutdownFuncs, lp.Shutdown)
	//otel.SetLoggerProvider(lp)

	return shutdown, err
}

func newStdOutTracerProvider(timeout time.Duration) (*trace.TracerProvider, error) {
	exporter, err := stdouttrace.New(stdouttrace.WithPrettyPrint())
	if err != nil {
		return nil, err
	}
	provider := trace.NewTracerProvider(
		trace.WithBatcher(exporter, trace.WithBatchTimeout(timeout)),
	)
	return provider, nil
}

func newStdOutMeterProvider(interval time.Duration) (*metric.MeterProvider, error) {
	exporter, err := stdoutmetric.New(stdoutmetric.WithPrettyPrint())
	if err != nil {
		return nil, err
	}
	provider := metric.NewMeterProvider(
		metric.WithReader(metric.NewPeriodicReader(exporter, metric.WithInterval(interval))),
	)
	return provider, nil
}

func newStdOutLoggerProvider() (*log.LoggerProvider, error) {
	exporter, err := stdoutlog.New(stdoutlog.WithPrettyPrint())
	if err != nil {
		return nil, err
	}
	provider := log.NewLoggerProvider(
		log.WithProcessor(log.NewBatchProcessor(exporter)),
	)
	return provider, nil
}

// Pushes metrics to the configured Prometheus Receiver OTLP endpoint.
func newOTLPMetricProvider(ctx context.Context, cfg config.TelemetryConfig) (*metric.MeterProvider, error) {
	endpoint := fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)
	exporter, err := otlpmetrichttp.New(ctx,
		otlpmetrichttp.WithEndpoint(endpoint),
		otlpmetrichttp.WithInsecure(), // Prometheus receiver is plain HTTP and should not be exposed
		otlpmetrichttp.WithURLPath("/api/v1/otlp/v1/metrics"),
	)
	if err != nil {
		return nil, err
	}
	provider := metric.NewMeterProvider(
		metric.WithReader(metric.NewPeriodicReader(
			exporter,
			metric.WithInterval(cfg.MeterInterval),
		)),
	)
	return provider, nil
}

// TODO: wrap into main w/ auth
func ServeMetrics(addr string) error {
	http.Handle("/metrics", promhttp.Handler())
	return http.ListenAndServe(addr, nil)
}
