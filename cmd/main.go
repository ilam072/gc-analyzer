package main

import (
	gcrest "github.com/ilam072/gc-analyzer/internal/gc/rest"
	metricsrest "github.com/ilam072/gc-analyzer/internal/metrics/rest"
	"log"
	"net/http"

	gc "github.com/ilam072/gc-analyzer/internal/gc/service"
	"github.com/ilam072/gc-analyzer/internal/metrics/runtime"
	metrics "github.com/ilam072/gc-analyzer/internal/metrics/service"
)

func main() {
	gcController := gc.NewController(100)

	stats := runtime.NewStats(gcController)
	metricsService := metrics.NewMetrics(stats)

	metricsHandler := metricsrest.NewMetricsHandler(metricsService)
	gcHandler := gcrest.NewGCHandler(gcController)

	http.HandleFunc("/metrics", metricsHandler.GetMetrics)
	http.HandleFunc("/gc", gcHandler.SetGCPercent)

	log.Println("Server started at :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
