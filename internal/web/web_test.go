package web

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/zinianly-aide/pbx-agent/internal/checkpoint"
	"github.com/zinianly-aide/pbx-agent/internal/failedevents"
	"github.com/zinianly-aide/pbx-agent/internal/logbuf"
	"github.com/zinianly-aide/pbx-agent/internal/parser"
)

type mockStatus struct{}

func (m *mockStatus) Status() map[string]any {
	return map[string]any{"rate": "10/s", "success": "95%", "rabbitmq": "connected", "elasticsearch": "connected"}
}

func TestDashboard(t *testing.T) {
	logs := logbuf.New(10)
	ckpt := checkpoint.New(t.TempDir() + "/ckpt.json")
	srv := &Server{Checkpoint: ckpt, Logs: logs, Status: &mockStatus{}}
	router := srv.Router()

	req := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	resp := w.Result()
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	s := string(body)
	if !strings.Contains(s, "PBX Agent Dashboard") {
		t.Fatalf("missing title: %s", s)
	}
	if !strings.Contains(s, "10/s") {
		t.Fatalf("missing rate")
	}
	if !strings.Contains(s, "95%") {
		t.Fatalf("missing success")
	}
}

func TestDashboardNoStatus(t *testing.T) {
	logs := logbuf.New(10)
	ckpt := checkpoint.New(t.TempDir() + "/ckpt.json")
	srv := &Server{Checkpoint: ckpt, Logs: logs, Status: nil}
	router := srv.Router()

	req := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	resp := w.Result()
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	s := string(body)
	// Should show defaults
	if !strings.Contains(s, "n/a") {
		t.Fatalf("expected n/a defaults: %s", s)
	}
}

func TestLogsViewer(t *testing.T) {
	logs := logbuf.New(10)
	logs.Add("line one")
	logs.Add("line two")
	ckpt := checkpoint.New(t.TempDir() + "/ckpt.json")
	srv := &Server{Checkpoint: ckpt, Logs: logs}
	router := srv.Router()

	req := httptest.NewRequest("GET", "/logs", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	resp := w.Result()
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	s := string(body)
	if !strings.Contains(s, "Recent Logs") {
		t.Fatalf("missing logs header: %s", s)
	}
	if !strings.Contains(s, "line one") || !strings.Contains(s, "line two") {
		t.Fatalf("missing log lines: %s", s)
	}
}

func TestLogsViewerNoLogs(t *testing.T) {
	srv := &Server{Logs: nil}
	router := srv.Router()
	req := httptest.NewRequest("GET", "/logs", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d", w.Code)
	}
}

func TestCheckpointGet(t *testing.T) {
	ckpt := checkpoint.New(t.TempDir() + "/ckpt.json")
	_ = ckpt.Save(checkpoint.State{Filename: "test.log", Offset: 12345})
	srv := &Server{Checkpoint: ckpt}
	router := srv.Router()

	req := httptest.NewRequest("GET", "/checkpoint", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	resp := w.Result()
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	s := string(body)
	if !strings.Contains(s, "Checkpoint Manager") {
		t.Fatalf("missing header: %s", s)
	}
	if !strings.Contains(s, "test.log") {
		t.Fatalf("missing filename: %s", s)
	}
}

func TestCheckpointPost(t *testing.T) {
	ckpt := checkpoint.New(t.TempDir() + "/ckpt.json")
	srv := &Server{Checkpoint: ckpt}
	router := srv.Router()

	body := "filename=new.log&offset=999"
	req := httptest.NewRequest("POST", "/checkpoint", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	resp := w.Result()
	resp.Body.Close()

	// Should redirect to /checkpoint
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("expected 303, got %d", resp.StatusCode)
	}
	loc := resp.Header.Get("Location")
	if loc != "/checkpoint" {
		t.Fatalf("location = %q", loc)
	}

	// Verify state was saved
	st, _ := ckpt.Load()
	if st.Filename != "new.log" || st.Offset != 999 {
		t.Fatalf("state = %#v", st)
	}
}

func TestRouterRegistration(t *testing.T) {
	srv := &Server{}
	router := srv.Router()
	if router == nil {
		t.Fatal("Router returned nil")
	}
}

func TestToFunction(t *testing.T) {
	cases := []struct {
		in  any
		out string
	}{
		{42, "42"},
		{"hello", "hello"},
		{true, "true"},
		{3.14, "3.14"},
		{json.Number("100"), "100"},
	}
	for _, c := range cases {
		got := to(c.in)
		if got != c.out {
			t.Errorf("to(%#v) = %q, want %q", c.in, got, c.out)
		}
	}
}

// --- mock failed queue ---

type mockFailedQueue struct {
	events []failedevents.Event
}

func (m *mockFailedQueue) List() ([]failedevents.Event, error) {
	return m.events, nil
}
func (m *mockFailedQueue) Clear() error {
	m.events = nil
	return nil
}
func (m *mockFailedQueue) Len() (int, error) {
	return len(m.events), nil
}
func (m *mockFailedQueue) RetryAll(ctx context.Context, fn func(context.Context, parser.PBXRecord) error) (int, int, error) {
	var ok, fail int
	for _, e := range m.events {
		if err := fn(ctx, e.Record); err != nil {
			fail++
		} else {
			ok++
		}
	}
	return ok, fail, nil
}

func TestFailedEventsEmpty(t *testing.T) {
	srv := &Server{FailedEvents: &mockFailedQueue{}}
	router := srv.Router()
	req := httptest.NewRequest("GET", "/failed", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d", w.Code)
	}
	body := w.Body.String()
	if !strings.Contains(body, "No failed events") {
		t.Fatalf("expected 'No failed events', got: %s", body)
	}
}

func TestFailedEventsNotConfigured(t *testing.T) {
	srv := &Server{FailedEvents: nil}
	router := srv.Router()
	req := httptest.NewRequest("GET", "/failed", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d", w.Code)
	}
	body := w.Body.String()
	if !strings.Contains(body, "not configured") {
		t.Fatalf("expected 'not configured', got: %s", body)
	}
}

func TestFailedEventsWithData(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	srv := &Server{
		FailedEvents: &mockFailedQueue{
			events: []failedevents.Event{
				{ID: "evt-1", Record: parser.PBXRecord{CallType: "OG", Caller: "1001", Callee: "1002"}, Error: "timeout", Timestamp: now},
				{ID: "evt-2", Record: parser.PBXRecord{CallType: "IC", Caller: "2001", Callee: "2002"}, Error: "refused", Timestamp: now},
			},
		},
	}
	router := srv.Router()
	req := httptest.NewRequest("GET", "/failed", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d", w.Code)
	}
	body := w.Body.String()
	if !strings.Contains(body, "evt-1") || !strings.Contains(body, "evt-2") {
		t.Fatalf("missing event IDs in: %s", body)
	}
	if !strings.Contains(body, "timeout") || !strings.Contains(body, "refused") {
		t.Fatalf("missing errors in: %s", body)
	}
	if !strings.Contains(body, "Retry All") {
		t.Fatalf("missing retry button: %s", body)
	}
	if !strings.Contains(body, "Clear All") {
		t.Fatalf("missing clear button: %s", body)
	}
}

func TestFailedEventsClear(t *testing.T) {
	now := time.Now()
	mq := &mockFailedQueue{
		events: []failedevents.Event{{ID: "evt-1", Record: parser.PBXRecord{CallType: "OG"}, Error: "err", Timestamp: now}},
	}
	srv := &Server{FailedEvents: mq}
	router := srv.Router()

	// Clear
	req := httptest.NewRequest("POST", "/failed/clear", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusSeeOther {
		t.Fatalf("expected 303, got %d", w.Code)
	}
	// Verify queue is empty
	events, _ := mq.List()
	if len(events) != 0 {
		t.Fatalf("expected 0 after clear, got %d", len(events))
	}
}

func TestFailedEventsClearNilQueue(t *testing.T) {
	srv := &Server{FailedEvents: nil}
	router := srv.Router()
	req := httptest.NewRequest("POST", "/failed/clear", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusSeeOther {
		t.Fatalf("expected 303, got %d", w.Code)
	}
}

func TestFailedEventsRetry(t *testing.T) {
	now := time.Now()
	mq := &mockFailedQueue{
		events: []failedevents.Event{{ID: "evt-1", Record: parser.PBXRecord{CallType: "OG"}, Error: "err", Timestamp: now}},
	}
	srv := &Server{FailedEvents: mq}
	router := srv.Router()

	req := httptest.NewRequest("POST", "/failed/retry", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusSeeOther {
		t.Fatalf("expected 303, got %d", w.Code)
	}
}

func TestFailedEventsRetryNilQueue(t *testing.T) {
	srv := &Server{FailedEvents: nil}
	router := srv.Router()
	req := httptest.NewRequest("POST", "/failed/retry", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusSeeOther {
		t.Fatalf("expected 303, got %d", w.Code)
	}
}

func TestEscFunction(t *testing.T) {
	cases := []struct {
		in, out string
	}{
		{"hello", "hello"},
		{"<script>", "&lt;script&gt;"},
		{"a&b", "a&amp;b"},
		{`"quote"`, "&#34;quote&#34;"},
	}
	for _, c := range cases {
		got := esc(c.in)
		if got != c.out {
			t.Errorf("esc(%q) = %q, want %q", c.in, got, c.out)
		}
	}
}
