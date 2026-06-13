package flinksrv

import (
	"context"
	"net/http"
	"testing"
	"time"
)

func TestNewServer(t *testing.T) {
	agg := NewAggregator()
	srv := NewServer(":0", agg)
	if srv == nil {
		t.Fatal("NewServer returned nil")
	}
	if srv.Aggregator != agg {
		t.Fatal("aggregator not set")
	}
}

func TestServerHandler(t *testing.T) {
	agg := NewAggregator()
	srv := NewServer(":0", agg)
	h := srv.Handler()
	if h == nil {
		t.Fatal("Handler returned nil")
	}
	// Make a request to verify routing
	req, _ := http.NewRequest("GET", "/api/v1/stats", nil)
	w := &mockResponseWriter{}
	h.ServeHTTP(w, req)
	if w.code != 200 {
		t.Fatalf("expected 200, got %d", w.code)
	}
}

func TestServerRunContextCancel(t *testing.T) {
	agg := NewAggregator()
	srv := NewServer(":0", agg)
	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan error, 1)
	go func() {
		done <- srv.Run(ctx)
	}()

	time.Sleep(50 * time.Millisecond)
	cancel()

	select {
	case err := <-done:
		if err != nil && err != http.ErrServerClosed {
			t.Fatalf("unexpected error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Run did not return after cancel")
	}
}

// mockResponseWriter implements http.ResponseWriter for testing.
type mockResponseWriter struct {
	code   int
	header http.Header
	buf    []byte
}

func (m *mockResponseWriter) Header() http.Header {
	if m.header == nil {
		m.header = make(http.Header)
	}
	return m.header
}
func (m *mockResponseWriter) Write(b []byte) (int, error) {
	m.buf = append(m.buf, b...)
	return len(b), nil
}
func (m *mockResponseWriter) WriteHeader(code int) { m.code = code }
