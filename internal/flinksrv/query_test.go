package flinksrv

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/zinianly-aide/pbx-agent/internal/parser"
)

func TestStatsHandlerEmpty(t *testing.T) {
	agg := NewAggregator()
	srv := NewServer(":0", agg)
	router := srv.Handler()

	req := httptest.NewRequest("GET", "/api/v1/stats", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	resp := w.Result()
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	var sr StatsResponse
	if err := json.Unmarshal(body, &sr); err != nil {
		t.Fatalf("json err: %v, body: %s", err, body)
	}
	if sr.ConnectRate != 0 {
		t.Fatalf("expected 0 connect rate, got %f", sr.ConnectRate)
	}
}

func TestStatsHandlerWithData(t *testing.T) {
	agg := NewAggregator()
	rec := parser.PBXRecord{
		CallType:     "OG",
		Seq:          "1",
		Caller:       "1001",
		CallerStatus: "OK",
		Callee:       "2001",
		Duration:     "30",
		EventTime:    time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC),
		EventID:      "id1",
	}
	agg.Ingest(rec)

	srv := NewServer(":0", agg)
	router := srv.Handler()

	req := httptest.NewRequest("GET", "/api/v1/stats?window=hour", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	resp := w.Result()
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d: %s", resp.StatusCode, body)
	}
	var sr StatsResponse
	if err := json.Unmarshal(body, &sr); err != nil {
		t.Fatalf("json err: %v", err)
	}
	if len(sr.HourBuckets) != 1 {
		t.Fatalf("expected 1 hour bucket, got %d", len(sr.HourBuckets))
	}
	if sr.HourBuckets[0].TotalCalls != 1 {
		t.Fatalf("expected 1 call, got %d", sr.HourBuckets[0].TotalCalls)
	}
	if sr.ConnectRate != 100.0 {
		t.Fatalf("expected 100%% connect, got %f", sr.ConnectRate)
	}
}

func TestStatsHandlerDayWindow(t *testing.T) {
	agg := NewAggregator()
	rec := parser.PBXRecord{
		CallType:     "OG",
		Seq:          "1",
		Caller:       "1001",
		CallerStatus: "OK",
		Callee:       "2001",
		Duration:     "30",
		EventTime:    time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC),
		EventID:      "id1",
	}
	agg.Ingest(rec)

	srv := NewServer(":0", agg)
	router := srv.Handler()

	req := httptest.NewRequest("GET", "/api/v1/stats?window=day", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	var sr StatsResponse
	body, _ := io.ReadAll(w.Result().Body)
	w.Result().Body.Close()
	json.Unmarshal(body, &sr)

	if len(sr.DayBuckets) != 1 {
		t.Fatalf("expected 1 day bucket, got %d", len(sr.DayBuckets))
	}
}

func TestHotExtensionsHandler(t *testing.T) {
	agg := NewAggregator()
	for i := 0; i < 5; i++ {
		agg.Ingest(testRec("OG", "1", "1001", "OK", "2001", "10", "2026-01-02", "10:00:00", "0"))
	}
	agg.Ingest(testRec("OG", "2", "1002", "OK", "2002", "20", "2026-01-02", "10:01:00", "0"))

	srv := NewServer(":0", agg)
	router := srv.Handler()

	req := httptest.NewRequest("GET", "/api/v1/hot-extensions?n=5", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	resp := w.Result()
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	if !strings.Contains(string(body), "1001") {
		t.Fatalf("expected 1001 in response: %s", body)
	}
}

func TestAbnormalHandler(t *testing.T) {
	agg := NewAggregator()
	agg.Ingest(testRec("OG", "1", "1001", "BUSY", "2001", "0", "2026-01-02", "10:00:00", "1"))

	srv := NewServer(":0", agg)
	router := srv.Handler()

	req := httptest.NewRequest("GET", "/api/v1/abnormal", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	resp := w.Result()
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	if !strings.Contains(string(body), "1001") {
		t.Fatalf("expected 1001 in abnormal: %s", body)
	}
	if !strings.Contains(string(body), "BUSY") {
		t.Fatalf("expected BUSY reason: %s", body)
	}
}

func TestHotOutsideLinesHandler(t *testing.T) {
	agg := NewAggregator()
	agg.Ingest(testRec("OG", "1", "1001", "OK", "9001", "10", "2026-01-02", "10:00:00", "0"))
	agg.Ingest(testRec("OG", "2", "1002", "OK", "9001", "10", "2026-01-02", "10:01:00", "0"))
	srv := NewServer(":0", agg)
	req := httptest.NewRequest("GET", "/api/v1/hot-outside-lines?n=1", nil)
	w := httptest.NewRecorder()
	srv.Handler().ServeHTTP(w, req)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "9001") {
		t.Fatalf("bad response %d %s", w.Code, w.Body.String())
	}
}

func TestFailedCallsHandler(t *testing.T) {
	agg := NewAggregator()
	agg.Ingest(testRec("OG", "1", "1001", "BUSY", "9001", "0", "2026-01-02", "10:00:00", "1"))
	srv := NewServer(":0", agg)
	req := httptest.NewRequest("GET", "/api/v1/failed-calls", nil)
	w := httptest.NewRecorder()
	srv.Handler().ServeHTTP(w, req)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "BUSY") {
		t.Fatalf("bad response %d %s", w.Code, w.Body.String())
	}
}
