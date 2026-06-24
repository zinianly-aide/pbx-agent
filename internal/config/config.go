package config

import (
	"gopkg.in/yaml.v3"
	"os"
	"runtime"
	"time"
)

type Config struct {
	Agent      AgentConfig      `yaml:"agent"`
	Input      InputConfig      `yaml:"input"`
	Checkpoint CheckpointConfig `yaml:"checkpoint"`
	Outputs    OutputsConfig    `yaml:"outputs"`
	Metrics    MetricsConfig    `yaml:"metrics"`
	Web        WebConfig        `yaml:"web"`
	FlinkSrv   FlinkSrvConfig   `yaml:"flinksrv"`
}
type AgentConfig struct {
	Name string `yaml:"name"`
}
type InputConfig struct {
	Path            string        `yaml:"path"`
	PollInterval    time.Duration `yaml:"poll_interval"`
	ParserFile      string        `yaml:"parser_file"`
	Parser          string        `yaml:"parser"`
	RecordSeparator string        `yaml:"record_separator"`
}
type CheckpointConfig struct {
	File string `yaml:"file"`
}
type OutputsConfig struct {
	RabbitMQ      RabbitMQConfig     `yaml:"rabbitmq"`
	Elasticsearch ESConfig           `yaml:"elasticsearch"`
	Flink         FlinkConfig        `yaml:"flink"`
	FailedEvents  FailedEventsConfig `yaml:"failed_events"`
}
type RabbitMQConfig struct {
	Enabled    bool   `yaml:"enabled"`
	URL        string `yaml:"url"`
	Exchange   string `yaml:"exchange"`
	RoutingKey string `yaml:"routing_key"`
	Confirm    bool   `yaml:"confirm"`
	Retry      int    `yaml:"retry"`
}
type ESConfig struct {
	Enabled   bool     `yaml:"enabled"`
	Addresses []string `yaml:"addresses"`
	Username  string   `yaml:"username"`
	Password  string   `yaml:"password"`
	Retry     int      `yaml:"retry"`
}
type FlinkConfig struct {
	Enabled bool   `yaml:"enabled"`
	URL     string `yaml:"url"`
	Retry   int    `yaml:"retry"`
}
type FailedEventsConfig struct {
	Enabled bool   `yaml:"enabled"`
	File    string `yaml:"file"`
	Max     int    `yaml:"max"`
}
type FlinkSrvConfig struct {
	Enabled  bool   `yaml:"enabled"`
	Addr     string `yaml:"addr"`
	RabbitMQ bool   `yaml:"rabbitmq_ingest"`
}
type MetricsConfig struct {
	Addr string `yaml:"addr"`
}
type WebConfig struct {
	Addr string `yaml:"addr"`
}

func defaultPaths() (logPath, ckptFile, failedFile string) {
	switch runtime.GOOS {
	case "windows":
		return "C:/pbx/logs/*.log", "C:/pbx-agent/state/checkpoint.json", "C:/pbx-agent/state/failed-events.jsonl"
	case "darwin":
		return "/var/log/pbx/*.log", "/usr/local/var/pbx-agent/state/checkpoint.json", "/usr/local/var/pbx-agent/state/failed-events.jsonl"
	default:
		return "/var/log/pbx/*.log", "/var/lib/pbx-agent/state/checkpoint.json", "/var/lib/pbx-agent/state/failed-events.jsonl"
	}
}

func Default() Config {
	logPath, ckptFile, failedFile := defaultPaths()
	return Config{
		Agent:      AgentConfig{Name: "pbx-agent"},
		Input:      InputConfig{Path: logPath, PollInterval: 2 * time.Second, RecordSeparator: "\n"},
		Checkpoint: CheckpointConfig{File: ckptFile},
		Outputs: OutputsConfig{
			RabbitMQ:      RabbitMQConfig{Enabled: true, URL: "amqp://guest:guest@localhost:5672/", Exchange: "pbx.cdr", RoutingKey: "pbx.cdr", Confirm: true, Retry: 3},
			Elasticsearch: ESConfig{Enabled: true, Addresses: []string{"http://localhost:9200"}, Retry: 3},
			Flink:         FlinkConfig{Enabled: false, URL: "http://localhost:8080/ingest/pbx", Retry: 3},
			FailedEvents:  FailedEventsConfig{Enabled: true, File: failedFile, Max: 10000},
		},
		FlinkSrv: FlinkSrvConfig{Enabled: false, Addr: ":9090", RabbitMQ: false},
		Metrics:  MetricsConfig{Addr: ":2112"},
		Web:      WebConfig{Addr: ":8088"},
	}
}
func Load(path string) (Config, error) {
	c := Default()
	if path == "" {
		return c, nil
	}
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return c, nil
	}
	if err != nil {
		return c, err
	}
	err = yaml.Unmarshal(b, &c)
	return c, err
}
