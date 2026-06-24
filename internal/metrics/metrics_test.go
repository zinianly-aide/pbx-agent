package metrics

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNew(t *testing.T) {
	m := New()
	if m == nil {
		t.Fatal("New returned nil")
	}
	if m.registry == nil {
		t.Fatal("registry is nil")
	}
}

func TestInstrumentCounters(t *testing.T) {
	m := New()
	m.Records.Inc()
	m.ParseErrors.Inc()
	m.RabbitPublish.Inc()
	m.ESPublish.Inc()
	m.FailedPublish.Inc()
	m.SinkSuccess.WithLabelValues("elasticsearch").Inc()
	m.SinkSuccess.WithLabelValues("flink").Add(2)
	m.SinkFailures.WithLabelValues("flink").Inc()

	m.Records.Add(5)
	m.ParseErrors.Add(2)
	m.FailedPublish.Add(3)

	handler := m.Handler()
	req := httptest.NewRequest("GET", "/metrics", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	resp := w.Result()
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	ct := resp.Header.Get("Content-Type")
	if ct == "" {
		t.Fatal("missing Content-Type")
	}
	s := string(body)
	if !contains(s, `pbx_records_total 6`) {
		t.Fatalf("missing records counter in:\n%s", s)
	}
	if !contains(s, `pbx_parse_errors_total 3`) {
		t.Fatalf("missing parse_errors counter in:\n%s", s)
	}
	if !contains(s, `pbx_rabbitmq_publish_total 1`) {
		t.Fatalf("missing rabbitmq counter in:\n%s", s)
	}
	if !contains(s, `pbx_es_publish_total 1`) {
		t.Fatalf("missing es counter in:\n%s", s)
	}
	if !contains(s, `pbx_failed_publish_total 4`) {
		t.Fatalf("missing failed_publish counter in:\n%s", s)
	}
	if !contains(s, `pbx_sink_publish_success_total{sink="elasticsearch"} 1`) || !contains(s, `pbx_sink_publish_success_total{sink="flink"} 2`) {
		t.Fatalf("missing sink success counters in:\n%s", s)
	}
	if !contains(s, `pbx_sink_publish_failure_total{sink="flink"} 1`) {
		t.Fatalf("missing sink failure counter in:\n%s", s)
	}
}

func TestHandler(t *testing.T) {
	m := New()
	h := m.Handler()
	if h == nil {
		t.Fatal("Handler returned nil")
	}
	req := httptest.NewRequest("GET", "/metrics", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && searchString(s, substr)
}

func searchString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
