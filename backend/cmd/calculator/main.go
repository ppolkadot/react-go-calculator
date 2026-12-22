package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"calculator/internal/api"
)

func main() {
	addr := os.Getenv("CALCULATOR_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	server := &http.Server{
		Addr:              addr,
		Handler:           api.NewHandler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
	}
	log.Printf("Calculator API listening on http://%s", addr)
	log.Fatal(server.ListenAndServe())
}
