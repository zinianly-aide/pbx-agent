package flinksrv

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/zinianly-aide/pbx-agent/internal/parser"
)

func TestIngestHandler(t *testing.T) {
	agg := NewAggregator()
	srv := NewServer(":0", agg)
	router := srv.Handler()

	// Build a record with known EventTime
	rec, err := parser.ParseRecord("OG*99*1999*OK*2999*60*2026-06-13*10:00:00*2026-06-13*10:01:00*acct**0", nil)
	if err != nil {
		t.Fatal(err)
	}

	body, _ := json.Marshal(rec)
	req := httptest.NewRequest("POST", "/api/v1/ingest", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	resp := w.Result()
	rBody, _ := io.ReadAll(resp.Body)
	resp.Body.Close()

	if resp.StatusCode != http.StatusAccepted {
		t.Fatalf("status = %d: %s", resp.StatusCode, rBody)
	}

	// Verify it was ingested
	// EventTime will be in Local timezone since we passed nil to ParseRecord
	// So the hour key depends on LOC. Let's just check total stats.
	dayKey := rec.EventTime.Format("2006-01-02")
	ds := agg.DayStats(dayKey)
	if ds.TotalCalls != 1 {
		t.Fatalf("expected 1 call in day bucket, got %d", ds.TotalCalls)
	}
}

func TestIngestHandlerBadJSON(t *testing.T) {
	agg := NewAggregator()
	srv := NewServer(":0", agg)
	router := srv.Handler()

	req := httptest.NewRequest("POST", "/api/v1/ingest", bytes.NewReader([]byte(`{bad json}`)))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	resp := w.Result()
	resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}
}
