package main

import (
    "net/http"
    "net/http/httptest"
    "testing"
)

func TestHealth(t *testing.T) {
    req := httptest.NewRequest("GET", "/health", nil)
    rr := httptest.NewRecorder()
    healthHandler(rr, req)
    if rr.Code != http.StatusOK {
        t.Fatalf("expected 200 got %d", rr.Code)
    }
}

func TestLogsHandlerBadMethod(t *testing.T) {
    req := httptest.NewRequest("GET", "/logs", nil)
    rr := httptest.NewRecorder()
    logsHandler(rr, req)
    if rr.Code != http.StatusMethodNotAllowed {
        t.Fatalf("expected 405 got %d", rr.Code)
    }
}
