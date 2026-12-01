package main

import (
	"log"
	"net/http"
	"time"

	"layarkaca/backend/internal/adapter/httpapi"
)

func main() {
	server := &http.Server{
		Addr:              "127.0.0.1:8080",
		Handler:           httpapi.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Fatal(server.ListenAndServe())
}
