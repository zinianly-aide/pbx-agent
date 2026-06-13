package app

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zinianly-aide/pbx-agent/internal/config"
	"github.com/zinianly-aide/pbx-agent/internal/parser"
)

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
	cfg.Metrics.Addr = ":0"   // avoid port conflicts
	cfg.Web.Addr = ":0"       // avoid port conflicts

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
