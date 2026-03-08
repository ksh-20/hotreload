package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

const VERSION = "1.0.0"

const greeting = "Hello from the hot-reloaded server!"

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "hotreload demo server v%s\n", VERSION)
		fmt.Fprintf(w, "Started at: %s\n", time.Now().Format(time.RFC3339))
	})

	mux.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		log.Printf("[%s] GET /hello from %s", VERSION, r.RemoteAddr)
		fmt.Fprintf(w, "%s\n", greeting)
	})

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"status":"ok","version":"%s"}`, VERSION)
	})

	addr := ":8080"
	log.Printf("server v%s listening on %s", VERSION, addr)
	log.Printf("try: curl http://localhost:8080/hello")

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("server error: %v", err)
	}
}