package main

import (
	"log"
	"net/http"
)

func main() {
    mux := http.NewServeMux()
    mux.HandleFunc("/health", healthHandler)
    mux.HandleFunc("/logs", logsHandler)

    log.Println("Starting ingestion API on :8080")
    if err := http.ListenAndServe(":8080", mux); err != nil {
        log.Fatalf("server error: %v", err)
    }
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
    w.WriteHeader(http.StatusOK)
    w.Write([]byte("ok"))
}
