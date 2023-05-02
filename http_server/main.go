package main

import (
	"code-executor/http_server/handlers"
	"log"
	"net/http"
)

func main() {
	// Start server and add handler
	http.HandleFunc("/execute", handlers.ExecuteHandler)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
