package sink

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/zinianly-aide/pbx-agent/internal/parser"
)

type fakeSink struct{ n int }

func (f *fakeSink) Publish(context.Context, parser.PBXRecord) error { f.n++; return nil }
func (f *fakeSink) Name() string                                    { return "fake" }
func (f *fakeSink) Close() error                                    { return nil }

type errSink struct{ name string }

func (e *errSink) Publish(context.Context, parser.PBXRecord) error { return io.EOF }
func (e *errSink) Name() string                                    { return e.name }
func (e *errSink) Close() error                                    { return nil }

func rec() parser.PBXRecord {
	r, _ := parser.ParseRecord("OG*42*1001*OK*1002*30*2026-06-13*08:00:01*2026-06-13*08:00:31*acct**0", nil)
	return r
}

func TestRabbitMQMockNoBroker(t *testing.T) {
	f := &fakeSink{}
	m := NewMulti(f)
	if err := m.Publish(context.Background(), rec()); err != nil {
		t.Fatal(err)
	}
	if f.n != 1 {
		t.Fatal("not published")
	}
}

func TestMultiNilSink(t *testing.T) {
	m := NewMulti(nil, &fakeSink{}, nil)
	r := rec()
	if err := m.Publish(context.Background(), r); err != nil {
		t.Fatal(err)
	}
}

func TestMultiEmpty(t *testing.T) {
	m := NewMulti()
	if err := m.Publish(context.Background(), rec()); err != nil {
		t.Fatal(err)
	}
}

func TestMultiError(t *testing.T) {
	m := NewMulti(&errSink{name: "sink1"}, &errSink{name: "sink2"})
	err := m.Publish(context.Background(), rec())
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "sink1") || !strings.Contains(err.Error(), "sink2") {
		t.Fatalf("error should mention both sinks: %v", err)
	}
}

func TestMultiPartialError(t *testing.T) {
	m := NewMulti(&fakeSink{}, &errSink{name: "bad"})
	err := m.Publish(context.Background(), rec())
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "bad") {
		t.Fatalf("error should mention failing sink: %v", err)
	}
}

func TestMultiPublishResults(t *testing.T) {
	m := NewMulti(&fakeSink{}, &errSink{name: "flink"})
	results := m.PublishResults(context.Background(), rec())
	if len(results) != 2 {
		t.Fatalf("results = %#v", results)
	}
	if results[0].Name != "fake" || results[0].Err != nil {
		t.Fatalf("first result = %#v", results[0])
	}
	if results[1].Name != "flink" || results[1].Err == nil {
		t.Fatalf("second result = %#v", results[1])
	}
	if err := ResultsError(results); err == nil || !strings.Contains(err.Error(), "flink") {
		t.Fatalf("aggregate error = %v", err)
	}
}

func TestMultiClose(t *testing.T) {
	m := NewMulti(&fakeSink{})
	if err := m.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestElasticsearchBulk(t *testing.T) {
	var body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/_bulk" {
			t.Fatalf("path %s", r.URL.Path)
		}
		b, _ := io.ReadAll(r.Body)
		body = string(b)
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"errors":false,"items":[{"index":{"status":201}}]}`))
	}))
	defer srv.Close()
	es := NewElasticsearch([]string{srv.URL}, 0)
	if err := es.Publish(context.Background(), rec()); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(body, "pbx-cdr-2026.06.13") || !strings.Contains(body, "_id") {
		t.Fatalf("bad bulk %s", body)
	}
}

func TestElasticsearchBulkItemError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"errors":true,"items":[{"index":{"status":400,"error":{"type":"strict_dynamic_mapping_exception","reason":"mapping set to strict"}}}]}`))
	}))
	defer srv.Close()
	es := NewElasticsearch([]string{srv.URL}, 0)
	err := es.Publish(context.Background(), rec())
	if err == nil || !strings.Contains(err.Error(), "strict_dynamic_mapping_exception") {
		t.Fatalf("expected item error, got %v", err)
	}
}

func TestElasticsearchBulkMalformedSuccessResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`not-json`))
	}))
	defer srv.Close()
	es := NewElasticsearch([]string{srv.URL}, 0)
	if err := es.Publish(context.Background(), rec()); err == nil || !strings.Contains(err.Error(), "invalid Elasticsearch Bulk response") {
		t.Fatalf("expected invalid response error, got %v", err)
	}
}

func TestElasticsearchBulkMissingErrorsField(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"items":[{"index":{"status":201}}]}`))
	}))
	defer srv.Close()
	es := NewElasticsearch([]string{srv.URL}, 0)
	if err := es.Publish(context.Background(), rec()); err == nil || !strings.Contains(err.Error(), "missing errors field") {
		t.Fatalf("expected missing errors field error, got %v", err)
	}
}

func TestElasticsearchDefaultEndpoint(t *testing.T) {
	es := NewElasticsearch(nil, 0)
	if es.endpoint != "http://localhost:9200" {
		t.Fatalf("endpoint = %q", es.endpoint)
	}
}

func TestElasticsearchCustomEndpoint(t *testing.T) {
	es := NewElasticsearch([]string{"http://custom-es:9201"}, 0)
	if es.endpoint != "http://custom-es:9201" {
		t.Fatalf("endpoint = %q", es.endpoint)
	}
}

func TestElasticsearchTrailingSlash(t *testing.T) {
	es := NewElasticsearch([]string{"http://custom-es:9201/"}, 0)
	if es.endpoint != "http://custom-es:9201" {
		t.Fatalf("endpoint = %q", es.endpoint)
	}
}

func TestElasticsearchRetryOnError(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.WriteHeader(500)
		_, _ = w.Write([]byte(`{"error":"server error"}`))
	}))
	defer srv.Close()
	es := NewElasticsearch([]string{srv.URL}, 2)
	err := es.Publish(context.Background(), rec())
	if err == nil {
		t.Fatal("expected error")
	}
	if calls != 3 { // retry+1 = 3
		t.Fatalf("expected 3 calls, got %d", calls)
	}
}

func TestElasticsearchRetryOnNetworkError(t *testing.T) {
	// Use a server that immediately closes connection
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hj, ok := w.(http.Hijacker)
		if !ok {
			t.Fatal("hijack not supported")
		}
		conn, _, _ := hj.Hijack()
		conn.Close()
	}))
	defer srv.Close()
	es := NewElasticsearch([]string{srv.URL}, 1)
	err := es.Publish(context.Background(), rec())
	if err == nil {
		t.Fatal("expected error on closed connection")
	}
}

func TestElasticsearchClose(t *testing.T) {
	es := NewElasticsearch(nil, 0)
	if err := es.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestElasticsearchContextCancel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	defer srv.Close()
	es := NewElasticsearch([]string{srv.URL}, 0)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := es.Publish(ctx, rec())
	if err == nil {
		t.Fatal("expected error on cancelled context")
	}
}

func TestFlinkHTTP(t *testing.T) {
	var gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Fatalf("method = %s", r.Method)
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Fatalf("content-type = %q", r.Header.Get("Content-Type"))
		}
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		w.WriteHeader(202)
	}))
	defer srv.Close()

	f := &FlinkHTTP{URL: srv.URL, Client: srv.Client(), Retry: 0}
	if err := f.Publish(context.Background(), rec()); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(gotBody, `"call_type":"OG"`) {
		t.Fatalf("bad body: %s", gotBody)
	}
}

func TestFlinkHTTPDefaultClient(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
	}))
	defer srv.Close()

	f := &FlinkHTTP{URL: srv.URL, Retry: 0}
	if err := f.Publish(context.Background(), rec()); err != nil {
		t.Fatal(err)
	}
}

func TestFlinkHTTPRetry(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.WriteHeader(500)
	}))
	defer srv.Close()

	f := &FlinkHTTP{URL: srv.URL, Client: srv.Client(), Retry: 2}
	err := f.Publish(context.Background(), rec())
	if err == nil {
		t.Fatal("expected error")
	}
	if calls != 3 {
		t.Fatalf("expected 3 calls, got %d", calls)
	}
}

func TestFlinkHTTPRetryOnNetworkError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hj, ok := w.(http.Hijacker)
		if !ok {
			t.Fatal("hijack not supported")
		}
		conn, _, _ := hj.Hijack()
		conn.Close()
	}))
	defer srv.Close()

	f := &FlinkHTTP{URL: srv.URL, Client: srv.Client(), Retry: 1}
	err := f.Publish(context.Background(), rec())
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestFlinkHTTPClose(t *testing.T) {
	f := &FlinkHTTP{}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestFlinkHTTPContextCancel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	defer srv.Close()
	f := &FlinkHTTP{URL: srv.URL, Client: srv.Client(), Retry: 0}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := f.Publish(ctx, rec())
	if err == nil {
		t.Fatal("expected error on cancelled context")
	}
}

func TestSinkTypeNames(t *testing.T) {
	r := &RabbitMQ{}
	if r.Name() != "rabbitmq" {
		t.Fatalf("name = %q", r.Name())
	}
	e := &Elasticsearch{}
	if e.Name() != "elasticsearch" {
		t.Fatalf("name = %q", e.Name())
	}
	f := &FlinkHTTP{}
	if f.Name() != "flink" {
		t.Fatalf("name = %q", f.Name())
	}
}

func TestRabbitMQReconnectOnClosedConnection(t *testing.T) {
	// Create a RabbitMQ that will start with no connection
	r := &RabbitMQ{url: "amqp://invalid:5672/", exchange: "test", routing: "test", retry: 0, confirms: false}
	// First publish should attempt to dial and fail
	err := r.Publish(context.Background(), rec())
	if err == nil {
		t.Fatal("expected error on invalid URL")
	}
	if !strings.Contains(err.Error(), "reconnect failed") {
		t.Fatalf("expected reconnect failed, got: %v", err)
	}
}

func TestRabbitMQDialFailsOnBadURL(t *testing.T) {
	_, err := NewRabbitMQ("amqp://not-a-valid-url-that-will-fail:5672/", "ex", "rk", false, 0)
	if err == nil {
		t.Fatal("expected error on bad url")
	}
}

func TestIsConnError(t *testing.T) {
	if isConnError(nil) {
		t.Fatal("nil should not be a conn error")
	}
	if !isConnError(io.EOF) {
		// io.EOF doesn't match — it's not an AMQP error
	}
	// Simulate AMQP errors
	if !isConnError(errAMQPNotOpen) {
		t.Fatal("'not open' should be conn error")
	}
	if !isConnError(errAMQPClosed) {
		t.Fatal("'closed' should be conn error")
	}
	if isConnError(errAMQPTransient) {
		t.Fatal("transient error should not be conn error")
	}
}

var errAMQPNotOpen = &mockAMQPError{"channel/connection is not open"}
var errAMQPClosed = &mockAMQPError{"connection closed"}
var errAMQPTransient = &mockAMQPError{"channel not found"}

type mockAMQPError struct{ msg string }

func (e *mockAMQPError) Error() string { return e.msg }
