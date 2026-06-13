# PBX Agent Linux Deployment

Linux support is provided for amd64 servers using a systemd service. Default Linux paths:

- Logs: `/var/log/pbx/*.log`
- Config: `/etc/pbx-agent/config.yaml`
- Binary: `/opt/pbx-agent/pbx-agent`
- Checkpoint: `/var/lib/pbx-agent/state/checkpoint.json`
- Failed events: `/var/lib/pbx-agent/state/failed-events.jsonl`

## Build

```bash
GOOS=linux GOARCH=amd64 go build -o dist/pbx-agent-linux-amd64 ./cmd/pbx-agent
```

Or:

```bash
make cross
```

## Install systemd service

```bash
sudo scripts/install-linux-systemd.sh
```

The script installs the binary, writes `/etc/systemd/system/pbx-agent.service`, enables it, and starts it.

Override paths if needed:

```bash
sudo INSTALL_DIR=/opt/pbx-agent CONFIG_DIR=/etc/pbx-agent STATE_DIR=/var/lib/pbx-agent/state LOG_DIR=/var/log/pbx BIN=dist/pbx-agent-linux-amd64 scripts/install-linux-systemd.sh
```

## Uninstall

```bash
sudo scripts/uninstall-linux-systemd.sh
```

Remove local data too:

```bash
sudo REMOVE_DATA=true scripts/uninstall-linux-systemd.sh
```

## Verify

```bash
systemctl status pbx-agent
journalctl -u pbx-agent -f
curl http://localhost:2112/metrics
curl http://localhost:8088/
```

## Failed event replay

Failed publish events are stored as JSONL at `/var/lib/pbx-agent/state/failed-events.jsonl`. Use Web UI -> Failed Events -> Retry All after RabbitMQ/Elasticsearch/Flink recovers.
