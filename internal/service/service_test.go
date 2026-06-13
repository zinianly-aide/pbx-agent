package service

import (
	"testing"
	"time"

	"github.com/zinianly-aide/pbx-agent/internal/config"
)

func TestProgramStartStop(t *testing.T) {
	cfg := config.Default()
	cfg.Input.Path = ""
	cfg.Outputs.RabbitMQ.Enabled = false
	cfg.Outputs.Elasticsearch.Enabled = false
	cfg.Outputs.Flink.Enabled = false

	p := &program{cfg: cfg}
	if err := p.Start(nil); err != nil {
		t.Fatal(err)
	}
	time.Sleep(20 * time.Millisecond)
	if p.cancel == nil {
		t.Fatal("cancel should be set after Start")
	}
	if err := p.Stop(nil); err != nil {
		t.Fatal(err)
	}
}

func TestProgramStopBeforeStart(t *testing.T) {
	p := &program{}
	if err := p.Stop(nil); err != nil {
		t.Fatal(err)
	}
}

func TestControlInvalidAction(t *testing.T) {
	cfg := config.Default()
	cfg.Agent.Name = "pbx-agent-test"
	if err := Control(cfg, "not-a-service-action"); err == nil {
		t.Fatal("expected invalid action error")
	}
}
