package main

import (
	"log"
	"net/http"
)

func main() {
	// Start server and add handler
	http.HandleFunc("/execute", executeHandler)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
