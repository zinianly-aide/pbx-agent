# Deployment

## Windows Server

1. Copy `pbx-agent.exe` and `config.yaml` to `C:\pbx-agent`.
2. Create `C:\pbx-agent\state`.
3. Update RabbitMQ/Elasticsearch endpoints.
4. Run as Administrator: `pbx-agent.exe -config C:\pbx-agent\config.yaml install` then `pbx-agent.exe start`.

## Linux

Use the Linux artifact from `dist/` or Docker Compose. Mount logs and state persistently.
