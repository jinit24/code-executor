package main

import (
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/execute", executeHandler)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
