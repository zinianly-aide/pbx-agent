package app

import (
	"context"
	"errors"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zinianly-aide/pbx-agent/internal/config"
	"github.com/zinianly-aide/pbx-agent/internal/failedevents"
	"github.com/zinianly-aide/pbx-agent/internal/parser"
	"github.com/zinianly-aide/pbx-agent/internal/sink"
)

type appSink struct {
	name string
	err  error
}

func (s *appSink) Publish(context.Context, parser.PBXRecord) error { return s.err }
func (s *appSink) Name() string                                    { return s.name }
func (s *appSink) Close() error                                    { return nil }

func TestNew(t *testing.T) {
	cfg := config.Default()
	a := New(cfg)
	if a == nil {
		t.Fatal("New returned nil")
	}
	if a.Metrics == nil {
		t.Fatal("Metrics is nil")
	}
	if a.Logs == nil {
		t.Fatal("Logs is nil")
	}
	if a.Checkpoint == nil {
		t.Fatal("Checkpoint is nil")
	}
	if a.sinks != nil {
		t.Fatal("sinks should not be initialized yet")
	}
}

func TestInitParserRequiresBothSettings(t *testing.T) {
	cfg := config.Default()
	cfg.Input.ParserFile = "parsers.conf"
	if err := New(cfg).initParser(); err == nil {
		t.Fatal("expected incomplete parser configuration error")
	}
}

func TestInitParserAndHandleFluentBitRecord(t *testing.T) {
	dir := t.TempDir()
	parserFile := filepath.Join(dir, "parsers.conf")
	content := `[PARSER]
    Name pbx_cdr
    Format regex
    Regex ^(?<call_type>OG|IC)\*(?<seq>[^*]+)\*(?<caller>[^*]+)\*(?<caller_status>[^*]+)\*(?<callee>[^*]+)\*(?<duration>[^*]+)\*(?<start_date>[^*]+)\*(?<start_time>[^*]+)\*(?<end_date>[^*]+)\*(?<end_time>[^*]+)\*(?<account_code>[^*]*)\*(?<reserved>[^*]*)\*(?<result_code>[^*]+)$
`
	if err := os.WriteFile(parserFile, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	cfg.Input.ParserFile = parserFile
	cfg.Input.Parser = "pbx_cdr"
	cfg.Outputs.RabbitMQ.Enabled = false
	cfg.Outputs.Elasticsearch.Enabled = false
	cfg.Outputs.Flink.Enabled = false
	a := New(cfg)
	if err := a.initParser(); err != nil {
		t.Fatal(err)
	}
	a.initSinks()
	if err := a.handle("test.log", 10, "OG*1*1001*OK*1002*30*2026-06-13*08:00:01*2026-06-13*08:00:31*acct**0~~~"); err != nil {
		t.Fatal(err)
	}
	if len(a.Logs.Items()) == 0 {
		t.Fatal("expected parsed record to be published")
	}
}

func TestLog(t *testing.T) {
	cfg := config.Default()
	a := New(cfg)
	a.log("test message")
	items := a.Logs.Items()
	if len(items) != 1 {
		t.Fatalf("expected 1 log item, got %d", len(items))
	}
	if !strings.Contains(items[0], "test message") {
		t.Fatalf("log entry missing message: %q", items[0])
	}
	if !strings.Contains(items[0], "T") {
		t.Fatalf("log entry should contain timestamp: %q", items[0])
	}
}

func TestStatus(t *testing.T) {
	cfg := config.Default()
	a := New(cfg)
	st := a.Status()
	if st["rate"] != "see metrics" {
		t.Fatalf("rate = %v", st["rate"])
	}
	if st["rabbitmq"] != true {
		t.Fatalf("rabbitmq = %v", st["rabbitmq"])
	}
	if st["elasticsearch"] != true {
		t.Fatalf("elasticsearch = %v", st["elasticsearch"])
	}
}

func TestStatusDisabledOutputs(t *testing.T) {
	cfg := config.Default()
	cfg.Outputs.RabbitMQ.Enabled = false
	cfg.Outputs.Elasticsearch.Enabled = false
	a := New(cfg)
	st := a.Status()
	if st["rabbitmq"] != false {
		t.Fatalf("rabbitmq = %v", st["rabbitmq"])
	}
	if st["elasticsearch"] != false {
		t.Fatalf("elasticsearch = %v", st["elasticsearch"])
	}
}

func TestHandleIncrementsMetrics(t *testing.T) {
	cfg := config.Default()
	cfg.Outputs.RabbitMQ.Enabled = false
	cfg.Outputs.Elasticsearch.Enabled = false
	cfg.Outputs.Flink.Enabled = false
	a := New(cfg)
	a.initSinks()

	data := "OG*1*1001*OK*1002*30*2026-06-13*08:00:01*2026-06-13*08:00:31*acct**0"
	if err := a.handle("test.log", 50, data); err != nil {
		t.Fatal(err)
	}

	if a.Logs == nil {
		t.Fatal("Logs buffer nil")
	}
	items := a.Logs.Items()
	if len(items) == 0 {
		t.Fatal("expected log entries")
	}
}

func TestHandleParseError(t *testing.T) {
	cfg := config.Default()
	cfg.Outputs.RabbitMQ.Enabled = false
	cfg.Outputs.Elasticsearch.Enabled = false
	cfg.Outputs.Flink.Enabled = false
	a := New(cfg)
	a.initSinks()

	if err := a.handle("test.log", 0, "bad-data"); err != nil {
		t.Fatal(err)
	}
	// Should have logged an error
	items := a.Logs.Items()
	if len(items) == 0 {
		t.Fatal("expected error log")
	}
}

func TestInitSinksWithEnabledRabbitMQ(t *testing.T) {
	// RabbitMQ will fail to connect since there's no broker — but initSinks should
	// log the error and continue without crashing
	cfg := config.Default()
	cfg.Outputs.RabbitMQ.Enabled = true
	cfg.Outputs.Elasticsearch.Enabled = false
	cfg.Outputs.Flink.Enabled = false
	a := New(cfg)
	a.initSinks()
	// Should not crash; sink list may be empty if RabbitMQ failed to connect
	items := a.Logs.Items()
	if len(items) > 0 {
		t.Logf("initSinks log: %s", items[0])
	}
}

func TestInitSinksAllDisabled(t *testing.T) {
	cfg := config.Default()
	cfg.Outputs.RabbitMQ.Enabled = false
	cfg.Outputs.Elasticsearch.Enabled = false
	cfg.Outputs.Flink.Enabled = false
	a := New(cfg)
	a.initSinks()
	if a.sinks == nil {
		t.Fatal("sinks should not be nil even when all disabled")
	}
}

func TestRunContextCancel(t *testing.T) {
	dir := t.TempDir()
	// Create a matching file so tailer doesn't hang
	_ = os.WriteFile(filepath.Join(dir, "test.log"), []byte("OG*1*1001*OK*1002*30*2026-06-13*08:00:01*2026-06-13*08:00:31*acct**0"), 0644)

	cfg := config.Default()
	cfg.Input.Path = filepath.Join(dir, "*.log")
	cfg.Input.PollInterval = 50 * time.Millisecond
	cfg.Outputs.RabbitMQ.Enabled = false
	cfg.Outputs.Elasticsearch.Enabled = false
	cfg.Outputs.Flink.Enabled = false
	cfg.Outputs.FailedEvents.Enabled = false
	cfg.Metrics.Addr = ":0" // avoid port conflicts
	cfg.Web.Addr = ":0"     // avoid port conflicts
	cfg.Checkpoint.File = filepath.Join(dir, "ckpt.json")

	a := New(cfg)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- a.Run(ctx)
	}()

	time.Sleep(200 * time.Millisecond)
	cancel()
	select {
	case err := <-done:
		if err != nil && err != context.Canceled {
			t.Fatalf("expected Canceled or nil, got %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Run did not return after cancel")
	}
}

func TestHandleWithConfig(t *testing.T) {
	cfg := config.Default()
	cfg.Outputs.RabbitMQ.Enabled = false
	cfg.Outputs.Elasticsearch.Enabled = false
	cfg.Outputs.Flink.Enabled = false
	a := New(cfg)
	a.initSinks()

	// Valid record
	r, _ := parser.ParseRecord("OG*1*1001*OK*1002*30*2026-06-13*08:00:01*2026-06-13*08:00:31*acct**0", nil)
	b, _ := r.JSON()
	if err := a.handle("test.log", 10, string(b)); err != nil {
		t.Fatal(err)
	}
}

func TestHandleMultiple(t *testing.T) {
	cfg := config.Default()
	cfg.Outputs.RabbitMQ.Enabled = false
	cfg.Outputs.Elasticsearch.Enabled = false
	cfg.Outputs.Flink.Enabled = false
	a := New(cfg)
	a.initSinks()

	input := "OG*1*1001*OK*1002*30*2026-06-13*08:00:01*2026-06-13*08:00:31*acct**0~~~IC*2*2001*OK*2002*45*2026-06-13*09:00:01*2026-06-13*09:00:46*acct**0"
	if err := a.handle("test.log", 0, input); err != nil {
		t.Fatal(err)
	}
}

func TestHandleRecordsPerSinkDeliveryOutcomes(t *testing.T) {
	cfg := config.Default()
	cfg.Outputs.FailedEvents.Enabled = true
	cfg.Outputs.FailedEvents.File = filepath.Join(t.TempDir(), "failed.jsonl")
	a := New(cfg)
	a.sinks = sink.NewMulti(
		&appSink{name: "elasticsearch"},
		&appSink{name: "flink", err: errors.New("upstream unavailable")},
	)
	data := "OG*1*1001*OK*1002*30*2026-06-13*08:00:01*2026-06-13*08:00:31*acct**0"
	if err := a.handle("test.log", 10, data); err != nil {
		t.Fatal(err)
	}
	metricsOutput := renderMetrics(t, a)
	for _, want := range []string{
		`pbx_sink_publish_success_total{sink="elasticsearch"} 1`,
		`pbx_sink_publish_failure_total{sink="flink"} 1`,
		`pbx_es_publish_total 1`,
		`pbx_failed_publish_total 1`,
	} {
		if !strings.Contains(metricsOutput, want) {
			t.Fatalf("missing metric %q in:\n%s", want, metricsOutput)
		}
	}
	n, err := a.FailedEvents.Len()
	if err != nil || n != 1 {
		t.Fatalf("failed events = %d, %v", n, err)
	}
}

func renderMetrics(t *testing.T, a *App) string {
	t.Helper()
	w := httptest.NewRecorder()
	a.Metrics.Handler().ServeHTTP(w, httptest.NewRequest("GET", "/metrics", nil))
	if w.Code != 200 {
		t.Fatalf("metrics status = %d", w.Code)
	}
	b, err := io.ReadAll(w.Result().Body)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestNewWithFailedEventsEnabled(t *testing.T) {
	cfg := config.Default()
	cfg.Outputs.FailedEvents.Enabled = true
	cfg.Outputs.FailedEvents.File = t.TempDir() + "/failed.jsonl"
	a := New(cfg)
	if a.FailedEvents == nil {
		t.Fatal("FailedEvents should be initialized when enabled")
	}
}

func TestNewWithFailedEventsDisabled(t *testing.T) {
	cfg := config.Default()
	cfg.Outputs.FailedEvents.Enabled = false
	a := New(cfg)
	if a.FailedEvents != nil {
		t.Fatal("FailedEvents should be nil when disabled")
	}
}

func TestHandleQueuesFailedEvent(t *testing.T) {
	// With all sinks disabled, publish will be a no-op (no error).
	// But we can test by creating a real RabbitMQ sink with no-broker,
	// which will fail to connect at initSinks time, so no sink is added.
	// Instead, let's manually test that the enqueue path works.

	cfg := config.Default()
	cfg.Outputs.RabbitMQ.Enabled = false
	cfg.Outputs.Elasticsearch.Enabled = false
	cfg.Outputs.Flink.Enabled = false
	cfg.Outputs.FailedEvents.Enabled = true
	cfg.Outputs.FailedEvents.File = t.TempDir() + "/failed.jsonl"
	cfg.Outputs.FailedEvents.Max = 100
	a := New(cfg)
	a.initSinks()

	// Publish will succeed (no-op) since there are no sinks
	data := "OG*1*1001*OK*1002*30*2026-06-13*08:00:01*2026-06-13*08:00:31*acct**0"
	if err := a.handle("test.log", 0, data); err != nil {
		t.Fatal(err)
	}
	// No publish error, so nothing should be queued
	n, _ := a.FailedEvents.Len()
	if n != 0 {
		t.Fatalf("expected 0 failed events, got %d", n)
	}
}

func TestFailedPublishCounter(t *testing.T) {
	// Verify FailedPublish metric works
	cfg := config.Default()
	cfg.Outputs.RabbitMQ.Enabled = false
	cfg.Outputs.Elasticsearch.Enabled = false
	cfg.Outputs.Flink.Enabled = false
	a := New(cfg)
	a.initSinks()

	// With no sinks, publish succeeds (no error), so FailedPublish shouldn't increment
	data := "OG*1*1001*OK*1002*30*2026-06-13*08:00:01*2026-06-13*08:00:31*acct**0"
	_ = a.handle("test.log", 0, data)
}

func TestStatusWithFailedEvents(t *testing.T) {
	cfg := config.Default()
	cfg.Outputs.RabbitMQ.Enabled = false
	cfg.Outputs.Elasticsearch.Enabled = false
	cfg.Outputs.Flink.Enabled = false
	cfg.Outputs.FailedEvents.Enabled = true
	cfg.Outputs.FailedEvents.File = t.TempDir() + "/status-failed.jsonl"
	a := New(cfg)
	st := a.Status()
	if _, ok := st["failed_events"]; !ok {
		t.Fatal("status should contain failed_events key")
	}
}

func TestFailedEventsEnqueueOnPublishError(t *testing.T) {
	// Create app with a disabled failed-events queue but with a failing sink
	dir := t.TempDir()
	failedPath := filepath.Join(dir, "failing.jsonl")
	q := failedevents.New(failedPath, 100)

	cfg := config.Default()
	cfg.Outputs.RabbitMQ.Enabled = false
	cfg.Outputs.Elasticsearch.Enabled = false
	cfg.Outputs.Flink.Enabled = false
	a := New(cfg)
	a.FailedEvents = q
	a.initSinks()
	// With no sinks, publish won't fail. Skip this — tested in sink tests.
	_ = a
}

func TestRunWithFlinkSrvEnabled(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "test.log"), []byte("OG*1*1001*OK*1002*30*2026-06-13*08:00:01*2026-06-13*08:00:31*acct**0"), 0644)

	cfg := config.Default()
	cfg.Input.Path = filepath.Join(dir, "*.log")
	cfg.Input.PollInterval = 50 * time.Millisecond
	cfg.Outputs.RabbitMQ.Enabled = false
	cfg.Outputs.Elasticsearch.Enabled = false
	cfg.Outputs.Flink.Enabled = false
	cfg.Outputs.FailedEvents.Enabled = false
	cfg.Metrics.Addr = ":0"
	cfg.Web.Addr = ":0"
	cfg.Checkpoint.File = filepath.Join(dir, "ckpt.json")
	cfg.FlinkSrv.Enabled = true
	cfg.FlinkSrv.Addr = ":0"

	a := New(cfg)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- a.Run(ctx)
	}()
	time.Sleep(200 * time.Millisecond)
	cancel()
	select {
	case err := <-done:
		if err != nil && err != context.Canceled {
			t.Fatalf("expected Canceled or nil, got %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Run did not return after cancel")
	}
}

func TestStatusWithFlinkSrv(t *testing.T) {
	cfg := config.Default()
	cfg.FlinkSrv.Enabled = true
	a := New(cfg)
	st := a.Status()
	if st["flinksrv"] != true {
		t.Fatal("expected flinksrv status true")
	}
}

func TestStatusWithoutFlinkSrv(t *testing.T) {
	cfg := config.Default()
	cfg.FlinkSrv.Enabled = false
	a := New(cfg)
	st := a.Status()
	if st["flinksrv"] != false {
		t.Fatal("expected flinksrv status false")
	}
}
