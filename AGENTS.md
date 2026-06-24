# AGENTS.md — pbx-agent

## Project overview

Go 1.24+ daemon that tails PBX CDR log files, parses `~~~`-delimited records, persists checkpoint offsets, emits JSON, and publishes to RabbitMQ + Elasticsearch (+ optional Flink HTTP). Module: `github.com/zinianly-aide/pbx-agent`.

## Essential commands

```bash
make test          # run all tests
make build         # build binary (./pbx-agent)
make cross         # build Windows + Linux + macOS amd64/arm64 to dist/
make cover         # test with coverage
docker compose up --build   # lab: RabbitMQ, ES, Kibana, agent
```

Single test:
```bash
go test ./internal/parser/...          # single package
go test -run TestParseStream ./...     # single test by name
```

## Architecture

**Entry**: `cmd/pbx-agent/main.go` → `app.New(cfg).Run(ctx)`

**Flow**: tail files → parse records → publish to multi-sink → checkpoint offsets

**Internal packages** (all under `internal/`):
- `app` — orchestration, sink init, record handling, retry logic
- `config` — YAML config with platform-aware defaults
- `tail` — Fluent Bit-style tail with poll interval
- `parser` — `~~~`-delimited record parsing (`OG`/`IC` records)
- `sink` — multi-sink publisher (RabbitMQ, Elasticsearch, Flink HTTP)
- `checkpoint` — offset persistence (JSON file)
- `failedevents` — failed event queue with retry
- `flinksrv` — optional realtime analytics server
- `metrics` — Prometheus metrics (`:2112/metrics`)
- `web` — Gin/HTMX/Bootstrap UI (`:8088`)
- `logbuf` — in-memory log buffer
- `service` — Windows/Linux/macOS service control

## Config conventions

- **Windows default**: `C:/pbx/logs/*.log`, `C:/pbx-agent/state/checkpoint.json`
- **Linux default**: `/var/log/pbx/*.log`, `/var/lib/pbx-agent/state/checkpoint.json`
- **macOS default**: `/var/log/pbx/*.log`, `/usr/local/var/pbx-agent/state/checkpoint.json`
- **Docker**: uses `configs/docker.yaml` (paths: `/logs/*.log`, `/state/`)
- `config.Load()` returns defaults when file is missing — tests can rely on this
- Platform detection: `runtime.GOOS` switch in `internal/config/config.go:72-80`

## Key runtime addresses

- Web UI: `http://localhost:8088/`
- Metrics: `http://localhost:2112/metrics`
- FlinkSrv analytics: `http://localhost:9090/api/v1/stats` (when `flinksrv.enabled=true`)
- Failed event replay: `http://localhost:8088/failed`

## Adding a new output sink

Implement the `sink.Sink` interface in `internal/sink/`, add config struct to `internal/config/config.go`, and wire it into `app.initSinks()` in `internal/app/app.go`.

## Docker lab

```bash
docker compose up --build
```

Starts: RabbitMQ (guest:guest@rabbitmq:5672, UI :15672), Elasticsearch (:9200), Kibana (:5601), and the agent (:2112, :8088, :9090).

## Cross-compile

```bash
make cross   # → dist/pbx-agent-{windows,linux,darwin}-{amd64,arm64}
```

## Windows service

```powershell
pbx-agent.exe -config C:\pbx-agent\config.yaml install
pbx-agent.exe start
pbx-agent.exe stop
pbx-agent.exe uninstall
```

## Linux systemd

Use `scripts/install-linux-systemd.sh` — defaults to `/var/log/pbx/*.log` + `/var/lib/pbx-agent/state/`.

## macOS launchd

Use `scripts/install-macos-launchd.sh` — defaults to `/var/log/pbx/*.log` + `/usr/local/var/pbx-agent/state/`.
