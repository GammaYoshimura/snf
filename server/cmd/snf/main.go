package main

import (
	"log"
	"net/http"
)

const address = "127.0.0.1:8080"

func routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	return mux
}

func main() {
	log.Printf("SNF escuchando en %s", address)
	log.Fatal(http.ListenAndServe(address, routes()))
}
