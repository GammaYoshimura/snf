package main

import (
	"log"
	"net/http"
)

const address = "127.0.0.1:8080"

func routes() http.Handler {
	mux := http.NewServeMux()
	guests := &sessions{tokens: make(map[string]*player)}
	mux.HandleFunc("POST /api/v1/guests", guests.open)
	mux.HandleFunc("GET /api/v1/me", guests.me)
	mux.HandleFunc("POST /api/v1/trips", guests.travel(liveRuntime()))
	mux.HandleFunc("POST /api/v1/upgrades", guests.upgrade)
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
