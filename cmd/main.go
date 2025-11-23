package main

import (
	"github.com/ilam072/gc-analyzer/internal/metrics/rest"
	"github.com/ilam072/gc-analyzer/internal/metrics/runtime"
	"github.com/ilam072/gc-analyzer/internal/metrics/service"
	"log"
	"net/http"

	_ "net/http/pprof"
)

func main() {
	stats := runtime.NewStats()
	metrics := service.NewMetrics(stats)
	metricsHandler := rest.NewMetricsHandler(metrics)

	http.HandleFunc("/metrics", metricsHandler.GetMetrics)

	log.Fatal(http.ListenAndServe(":8080", nil))
}
