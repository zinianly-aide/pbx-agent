# Deployment

## Linux

Linux amd64 is supported as a first-class target. Build with:

```bash
GOOS=linux GOARCH=amd64 go build -o dist/pbx-agent-linux-amd64 ./cmd/pbx-agent
```

Install as a systemd service:

```bash
sudo scripts/install-linux-systemd.sh
```

Default Linux paths are `/var/log/pbx/*.log`, `/etc/pbx-agent/config.yaml`, `/var/lib/pbx-agent/state/checkpoint.json`, and `/var/lib/pbx-agent/state/failed-events.jsonl`.

Uninstall:

```bash
sudo scripts/uninstall-linux-systemd.sh
```

## Windows

Use `README-Windows.md` plus `scripts/install-service.ps1` and `scripts/uninstall-service.ps1` for Windows Server 2019/2022 and Windows 11 deployment.


## Windows Server

1. Copy `pbx-agent.exe` and `config.yaml` to `C:\pbx-agent`.
2. Create `C:\pbx-agent\state`.
3. Update RabbitMQ/Elasticsearch endpoints.
4. Run as Administrator: `pbx-agent.exe -config C:\pbx-agent\config.yaml install` then `pbx-agent.exe start`.

## Linux

Use the Linux artifact from `dist/` or Docker Compose. Mount logs and state persistently.
