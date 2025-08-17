package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"time"
)

type LogEntry struct {
    Host      string      `json:"host"`
    Source    string      `json:"source"`
    Message   interface{} `json:"message"`
    Level     string      `json:"level"`
    Timestamp string      `json:"timestamp"`
}

func logsHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        w.WriteHeader(http.StatusMethodNotAllowed)
        return
    }

    body, err := io.ReadAll(r.Body)
    if err != nil {
        http.Error(w, "bad request", http.StatusBadRequest)
        return
    }

    var entry LogEntry
    if err := json.Unmarshal(body, &entry); err != nil {
        http.Error(w, "invalid json", http.StatusBadRequest)
        return
    }

    if entry.Timestamp == "" {
        entry.Timestamp = time.Now().UTC().Format(time.RFC3339)
    }

    log.Printf("Received telemetry data from %s", entry.Host)
    go func() {
        if err := indexToOpenSearch(entry); err != nil {
            log.Printf("Failed to index to OpenSearch: %v", err)
        }
    }()
    w.WriteHeader(http.StatusOK)
    w.Write([]byte("received"))
}
