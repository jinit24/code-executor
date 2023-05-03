package main

import (
	"github.com/jinit24/code-executor/http_server/handlers"
	"github.com/jinit24/code-executor/http_server/middleware"
	"log"
	"net/http"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	// Start server and add handler
	http.HandleFunc("/execute", middleware.Metrics(handlers.ExecuteHandler))
	http.Handle("/metrics", promhttp.Handler())
	http.ListenAndServe(":8080", nil)

	log.Fatal(http.ListenAndServe(":8080", nil))
}
