package main

import (
    "bytes"
    "crypto/tls"
    "encoding/json"
    "fmt"
    "log"
    "net/http"
    "os"
)

var opensearchURL = os.Getenv("OPENSEARCH_URL")

func indexToOpenSearch(entry LogEntry) error {
    if opensearchURL == "" {
        opensearchURL = "http://localhost:9200"
    }
    
    client := &http.Client{
        Transport: &http.Transport{
            TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
        },
    }
    
    url := fmt.Sprintf("%s/telemetry-logs/_doc", opensearchURL)
    b, _ := json.Marshal(entry)
    
    req, err := http.NewRequest("POST", url, bytes.NewBuffer(b))
    if err != nil {
        return err
    }
    
    req.Header.Set("Content-Type", "application/json")
    req.SetBasicAuth("admin", "admin")
    
    resp, err := client.Do(req)
    if err != nil {
        return err
    }
    defer resp.Body.Close()
    
    if resp.StatusCode >= 300 {
        log.Printf("OpenSearch error: status %d", resp.StatusCode)
        return fmt.Errorf("opensearch status %d", resp.StatusCode)
    }
    log.Printf("Successfully indexed to OpenSearch")
    return nil
}
