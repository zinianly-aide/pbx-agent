package config

import (
	"os"
	"path/filepath"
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
