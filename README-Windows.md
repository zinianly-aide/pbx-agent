# PBX Agent Windows Deployment

Target platforms: Windows Server 2019, Windows Server 2022, Windows 11.

## Package contents

Recommended layout:

```text
C:\pbx-agent\
  pbx-agent.exe
  config.yaml
  state\
    checkpoint.json
    failed-events.jsonl
C:\pbx\logs\
  *.log
```

## Build Windows binary

From a Go build host:

```bash
GOOS=windows GOARCH=amd64 go build -o dist/pbx-agent-windows-amd64.exe ./cmd/pbx-agent
```

Or:

```bash
make cross
```

## Install service

Open PowerShell as Administrator:

```powershell
Set-ExecutionPolicy -ExecutionPolicy RemoteSigned -Scope Process
.\scripts\install-service.ps1 -InstallDir C:\pbx-agent -ConfigPath C:\pbx-agent\config.yaml -BinaryPath .\dist\pbx-agent-windows-amd64.exe
```

The script copies the binary, creates state/log directories, installs the service via `github.com/kardianos/service`, and starts it.

Manual equivalent:

```powershell
C:\pbx-agent\pbx-agent.exe -config C:\pbx-agent\config.yaml install
C:\pbx-agent\pbx-agent.exe -config C:\pbx-agent\config.yaml start
```

## Stop / uninstall

```powershell
.\scripts\uninstall-service.ps1 -InstallDir C:\pbx-agent -ConfigPath C:\pbx-agent\config.yaml
```

Remove local state too:

```powershell
.\scripts\uninstall-service.ps1 -RemoveData
```

## Verify

- Service status: `Get-Service pbx-agent`
- Metrics: `http://localhost:2112/metrics`
- Web UI: `http://localhost:8088/`
- Checkpoint: `C:\pbx-agent\state\checkpoint.json`
- Failed events queue: `C:\pbx-agent\state\failed-events.jsonl`

## Failed event replay

If RabbitMQ/Elasticsearch/Flink is temporarily unavailable, failed publish events are appended to the local JSONL failed-events file. Use Web UI -> Failed Events -> Retry All after downstream services recover.
