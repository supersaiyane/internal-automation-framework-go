package telemetry

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/spf13/viper"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	"go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/semconv/v1.24.0"
	"google.golang.org/grpc"
)

var (
	tp *trace.TracerProvider
	mp *metric.MeterProvider
	srv *http.Server
)

func Init() error {
	if viper.GetBool("telemetry.prometheus.enabled") {
		port := viper.GetInt("telemetry.prometheus.port")
		mux := http.NewServeMux()
		mux.Handle("/metrics", promhttp.Handler())
		srv = &http.Server{Addr: ":" + fmt.Sprintf("%d", port), Handler: mux}
		go func() {
			if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				log.Printf("prometheus server error: %v", err)
			}
		}()
	}
	res, _ := resource.Merge(resource.Default(), resource.NewWithAttributes(semconv.SchemaURL, semconv.ServiceName("iaf-cli")))
	if ep := viper.GetString("telemetry.otlp_endpoint"); ep != "" {
		conn, err := grpc.Dial(ep, grpc.WithInsecure())
		if err != nil { return err }
		exp, err := otlptracegrpc.New(context.Background(), otlptracegrpc.WithGRPCConn(conn))
		if err != nil { return err }
		tp = trace.NewTracerProvider(trace.WithBatcher(exp), trace.WithResource(res))
		otel.SetTracerProvider(tp)
		mexp, err := otlpmetricgrpc.New(context.Background(), otlpmetricgrpc.WithGRPCConn(conn))
		if err != nil { return err }
		mp = metric.NewMeterProvider(metric.WithReader(metric.NewPeriodicReader(mexp)), metric.WithResource(res))
	}
	return nil
}

func Shutdown() {
	if tp != nil { _ = tp.Shutdown(context.Background()) }
	if mp != nil { _ = mp.Shutdown(context.Background()) }
	if srv != nil { _ = srv.Shutdown(context.Background()) }
}
