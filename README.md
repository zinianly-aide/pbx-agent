# PBX Log Agent

Windows Server-compatible Go 1.24+ agent for PBX CDR logs. It tails PBX log files with Fluent Bit Tail + Parser style behavior, parses `OG`/`IC` `~~~`-delimited records with `*` fields, persists checkpoint offsets, emits JSON, publishes to RabbitMQ, Elasticsearch Bulk API, and optional Flink HTTP, and exposes Prometheus metrics plus a small Gin/HTMX/Bootstrap web UI.

## Quick start

```bash
go test ./...
go build ./cmd/pbx-agent
./pbx-agent -config configs/config.yaml
```

Windows service commands:

```powershell
pbx-agent.exe -config C:\pbx-agent\config.yaml install
pbx-agent.exe start
pbx-agent.exe stop
pbx-agent.exe uninstall
```

Linux systemd deployment is supported with `scripts/install-linux-systemd.sh` and defaults to `/var/log/pbx/*.log` plus `/var/lib/pbx-agent/state/`.

macOS launchd deployment is supported with `scripts/install-macos-launchd.sh` and defaults to `/var/log/pbx/*.log` plus `/usr/local/var/pbx-agent/state/`.

Deployment guides:

- `README-Windows.md`
- `README-Linux.md`
- `README-macOS.md`

Metrics: `http://localhost:2112/metrics`
Web UI: `http://localhost:8088/`
Failed event replay: `http://localhost:8088/failed`
Flink-style realtime analytics API (when `flinksrv.enabled=true`): `http://localhost:9090/api/v1/stats`

## Defaults

- agent.name: `pbx-agent`
- input.path: `C:/pbx/logs/*.log`
- checkpoint.file: `C:/pbx-agent/state/checkpoint.json`
- outputs.rabbitmq.enabled: `true`
- outputs.elasticsearch.enabled: `true`
- outputs.flink.enabled: `false`

## Fluent Bit-compatible parser

To parse a PBX format through a named Fluent Bit classic `parsers.conf` regex parser, configure `input.parser_file` and `input.parser`. The tailer keeps incomplete data after the configured `input.record_separator` uncheckpointed, so records split across writes are retried intact. A working example and supported directive list are in [docs/fluentbit-compatibility.md](docs/fluentbit-compatibility.md).

## Build artifacts

```bash
make cross
```

Creates Windows, Linux, and macOS (amd64 + arm64) binaries in `dist/`.

## Docker lab

```bash
docker compose up --build
```

Starts RabbitMQ, Elasticsearch, Kibana, and the agent.
