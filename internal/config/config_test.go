package config

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestDefault(t *testing.T) {
	c := Default()
	if c.Agent.Name != "pbx-agent" {
		t.Fatalf("bad name %q", c.Agent.Name)
	}
	if c.Input.PollInterval != 2*time.Second {
		t.Fatalf("bad poll interval %v", c.Input.PollInterval)
	}
	if c.Input.RecordSeparator != "\n" {
		t.Fatalf("bad record separator %q", c.Input.RecordSeparator)
	}
	if c.Outputs.RabbitMQ.URL != "amqp://guest:guest@localhost:5672/" {
		t.Fatalf("bad rabbitmq url %q", c.Outputs.RabbitMQ.URL)
	}
	if c.Outputs.RabbitMQ.Retry != 3 {
		t.Fatalf("bad retry %d", c.Outputs.RabbitMQ.Retry)
	}
	if c.Metrics.Addr != ":2112" {
		t.Fatalf("bad metrics addr %q", c.Metrics.Addr)
	}
	if c.Web.Addr != ":8088" {
		t.Fatalf("bad web addr %q", c.Web.Addr)
	}
	if !c.Outputs.FailedEvents.Enabled {
		t.Fatal("failed_events should be enabled by default")
	}
	if c.Outputs.FailedEvents.Max != 10000 {
		t.Fatalf("failed_events max = %d", c.Outputs.FailedEvents.Max)
	}
	if c.FlinkSrv.Enabled != false {
		t.Fatal("flinksrv should be disabled by default")
	}
	if c.FlinkSrv.Addr != ":9090" {
		t.Fatalf("flinksrv addr = %q", c.FlinkSrv.Addr)
	}
}

func TestDefaultOSPaths(t *testing.T) {
	c := Default()
	if runtime.GOOS == "windows" {
		if c.Input.Path != "C:/pbx/logs/*.log" {
			t.Fatalf("on windows, path = %q", c.Input.Path)
		}
		if c.Checkpoint.File != "C:/pbx-agent/state/checkpoint.json" {
			t.Fatalf("on windows, checkpoint = %q", c.Checkpoint.File)
		}
		if c.Outputs.FailedEvents.File != "C:/pbx-agent/state/failed-events.jsonl" {
			t.Fatalf("on windows, failed_events = %q", c.Outputs.FailedEvents.File)
		}
	} else if runtime.GOOS == "darwin" {
		if c.Input.Path != "/var/log/pbx/*.log" {
			t.Fatalf("on darwin, path = %q", c.Input.Path)
		}
		if c.Checkpoint.File != "/usr/local/var/pbx-agent/state/checkpoint.json" {
			t.Fatalf("on darwin, checkpoint = %q", c.Checkpoint.File)
		}
		if c.Outputs.FailedEvents.File != "/usr/local/var/pbx-agent/state/failed-events.jsonl" {
			t.Fatalf("on darwin, failed_events = %q", c.Outputs.FailedEvents.File)
		}
	} else {
		if c.Input.Path != "/var/log/pbx/*.log" {
			t.Fatalf("on linux, path = %q", c.Input.Path)
		}
		if c.Checkpoint.File != "/var/lib/pbx-agent/state/checkpoint.json" {
			t.Fatalf("on linux, checkpoint = %q", c.Checkpoint.File)
		}
		if c.Outputs.FailedEvents.File != "/var/lib/pbx-agent/state/failed-events.jsonl" {
			t.Fatalf("on linux, failed_events = %q", c.Outputs.FailedEvents.File)
		}
	}
}

func TestLoadEmptyPath(t *testing.T) {
	c, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if c.Agent.Name != "pbx-agent" {
		t.Fatalf("expected defaults")
	}
}

func TestLoadNonExistent(t *testing.T) {
	c, err := Load("/tmp/nonexistent-pbx-agent-config.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if c.Agent.Name != "pbx-agent" {
		t.Fatalf("expected defaults on missing file")
	}
}

func TestLoadValidYAML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	content := `
agent:
  name: test-agent
input:
  path: /var/log/*.log
  poll_interval: 5s
  parser_file: /etc/pbx-agent/parsers.conf
  parser: pbx_cdr
  record_separator: "\n"
checkpoint:
  file: /tmp/ckpt.json
outputs:
  rabbitmq:
    enabled: false
    url: amqp://custom:pass@host:5672/
    exchange: test.exchange
    routing_key: test.key
    retry: 5
  elasticsearch:
    enabled: false
    addresses: ["http://es:9200"]
    retry: 2
  flink:
    enabled: true
    url: http://flink:8080/ingest
    retry: 1
  failed_events:
    enabled: false
    file: /tmp/failed.jsonl
    max: 5000
flinksrv:
  enabled: true
  addr: :9099
  rabbitmq_ingest: true
metrics:
  addr: ":9090"
web:
  addr: ":9099"
`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	c, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if c.Agent.Name != "test-agent" {
		t.Fatalf("agent name: got %q want %q", c.Agent.Name, "test-agent")
	}
	if c.Input.Path != "/var/log/*.log" {
		t.Fatalf("input path: got %q", c.Input.Path)
	}
	if c.Input.PollInterval != 5*time.Second {
		t.Fatalf("poll interval: got %v", c.Input.PollInterval)
	}
	if c.Input.ParserFile != "/etc/pbx-agent/parsers.conf" || c.Input.Parser != "pbx_cdr" {
		t.Fatalf("fluent bit parser config: %+v", c.Input)
	}
	if c.Input.RecordSeparator != "\n" {
		t.Fatalf("record separator: got %q", c.Input.RecordSeparator)
	}
	if c.Checkpoint.File != "/tmp/ckpt.json" {
		t.Fatalf("checkpoint file: got %q", c.Checkpoint.File)
	}
	if c.Outputs.RabbitMQ.Enabled != false {
		t.Fatalf("rabbitmq enabled should be false")
	}
	if c.Outputs.RabbitMQ.URL != "amqp://custom:pass@host:5672/" {
		t.Fatalf("rabbitmq url: got %q", c.Outputs.RabbitMQ.URL)
	}
	if c.Outputs.RabbitMQ.Exchange != "test.exchange" {
		t.Fatalf("rabbitmq exchange: got %q", c.Outputs.RabbitMQ.Exchange)
	}
	if c.Outputs.RabbitMQ.RoutingKey != "test.key" {
		t.Fatalf("rabbitmq routing key: got %q", c.Outputs.RabbitMQ.RoutingKey)
	}
	if c.Outputs.RabbitMQ.Retry != 5 {
		t.Fatalf("rabbitmq retry: got %d", c.Outputs.RabbitMQ.Retry)
	}
	if c.Outputs.Elasticsearch.Enabled != false {
		t.Fatalf("es enabled should be false")
	}
	if len(c.Outputs.Elasticsearch.Addresses) != 1 || c.Outputs.Elasticsearch.Addresses[0] != "http://es:9200" {
		t.Fatalf("es addresses: got %v", c.Outputs.Elasticsearch.Addresses)
	}
	if c.Outputs.Elasticsearch.Retry != 2 {
		t.Fatalf("es retry: got %d", c.Outputs.Elasticsearch.Retry)
	}
	if c.Outputs.Flink.Enabled != true {
		t.Fatalf("flink enabled should be true")
	}
	if c.Outputs.Flink.URL != "http://flink:8080/ingest" {
		t.Fatalf("flink url: got %q", c.Outputs.Flink.URL)
	}
	if c.Outputs.Flink.Retry != 1 {
		t.Fatalf("flink retry: got %d", c.Outputs.Flink.Retry)
	}
	if c.Outputs.FailedEvents.Enabled != false {
		t.Fatalf("failed_events enabled should be false")
	}
	if c.Outputs.FailedEvents.File != "/tmp/failed.jsonl" {
		t.Fatalf("failed_events file: got %q", c.Outputs.FailedEvents.File)
	}
	if c.Outputs.FailedEvents.Max != 5000 {
		t.Fatalf("failed_events max: got %d", c.Outputs.FailedEvents.Max)
	}
	if c.FlinkSrv.Enabled != true {
		t.Fatal("flinksrv should be enabled")
	}
	if c.FlinkSrv.Addr != ":9099" {
		t.Fatalf("flinksrv addr = %q", c.FlinkSrv.Addr)
	}
	if c.FlinkSrv.RabbitMQ != true {
		t.Fatal("flinksrv rabbitmq_ingest should be true")
	}
	if c.Metrics.Addr != ":9090" {
		t.Fatalf("metrics addr: got %q", c.Metrics.Addr)
	}
	if c.Web.Addr != ":9099" {
		t.Fatalf("web addr: got %q", c.Web.Addr)
	}
}

func TestLoadPartialYAML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "partial.yaml")
	content := `agent:
  name: partial-agent
`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	c, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if c.Agent.Name != "partial-agent" {
		t.Fatalf("agent name should be overridden")
	}
	// Other fields should remain defaults
	if c.Input.PollInterval != 2*time.Second {
		t.Fatalf("poll interval should be default: got %v", c.Input.PollInterval)
	}
	if c.Metrics.Addr != ":2112" {
		t.Fatalf("metrics addr should be default: got %q", c.Metrics.Addr)
	}
}

func TestLoadBadYAML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.yaml")
	content := `agent: [bad: yaml`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	_, err := Load(path)
	if err == nil {
		t.Fatal("expected error for bad YAML")
	}
}

func TestLoadBrokenFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "broken.yaml")
	// Write an empty file that can't be parsed
	if err := os.WriteFile(path, []byte("::invalid"), 0644); err != nil {
		t.Fatal(err)
	}
	_, err := Load(path)
	if err == nil {
		t.Fatal("expected error")
	}
}
