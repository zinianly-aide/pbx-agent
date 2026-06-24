# PBX Agent - macOS Deployment

## Prerequisites

- macOS 12+ (Monterey or later)
- RabbitMQ and Elasticsearch running locally or accessible via network

## Quick Start

```bash
# Build for your Mac
make build

# Or build for both Intel and Apple Silicon
make cross

# Run directly
./pbx-agent -config configs/macos.yaml
```

## Default Paths (macOS)

- Logs: `/var/log/pbx/*.log`
- State: `/usr/local/var/pbx-agent/state/`
- Config: `/usr/local/etc/pbx-agent/config.yaml`

## Launchd Installation

The recommended way to run pbx-agent on macOS is via launchd:

```bash
# Build and install
make cross
sudo scripts/install-macos-launchd.sh
```

This will:
1. Install the binary to `/usr/local/opt/pbx-agent/`
2. Create config at `/usr/local/etc/pbx-agent/config.yaml` (if not exists)
3. Create state directory at `/usr/local/var/pbx-agent/state/`
4. Install and start the launchd service

### Manual launchd Setup

```bash
# Copy binary
cp dist/pbx-agent-darwin-arm64 /usr/local/opt/pbx-agent/pbx-agent
chmod +x /usr/local/opt/pbx-agent/pbx-agent

# Create config
mkdir -p /usr/local/etc/pbx-agent
cp configs/macos.yaml /usr/local/etc/pbx-agent/config.yaml

# Create state directory
mkdir -p /usr/local/var/pbx-agent/state

# Create launchd plist
cat > ~/Library/LaunchAgents/com.zinianly-aide.plist << 'PLIST'
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key>
  <string>com.zinianly-aide.pbx-agent</string>
  <key>ProgramArguments</key>
  <array>
    <string>/usr/local/opt/pbx-agent/pbx-agent</string>
    <string>-config</string>
    <string>/usr/local/etc/pbx-agent/config.yaml</string>
  </array>
  <key>RunAtLoad</key>
  <true/>
  <key>KeepAlive</key>
  <true/>
  <key>StandardOutPath</key>
  <string>/tmp/pbx-agent.stdout.log</string>
  <key>StandardErrorPath</key>
  <string>/tmp/pbx-agent.stderr.log</string>
</dict>
</plist>
PLIST

# Load service
launchctl load ~/Library/LaunchAgents/com.zinianly-aide.plist
```

### Managing the Service

```bash
# Stop
launchctl unload ~/Library/LaunchAgents/com.zinianly-aide.plist

# Start
launchctl load ~/Library/LaunchAgents/com.zinianly-aide.plist

# Check logs
tail -f /tmp/pbx-agent.stdout.log
tail -f /tmp/pbx-agent.stderr.log
```

## Configuration

Edit `/usr/local/etc/pbx-agent/config.yaml` to configure:

- **Input path**: Where to find PBX log files
- **RabbitMQ**: Connection URL, exchange, routing key
- **Elasticsearch**: Cluster addresses
- **Flink** (optional): HTTP ingest endpoint
- **Metrics**: Prometheus endpoint (default `:2112`)
- **Web UI**: Dashboard endpoint (default `:8088`)

Example minimal config:

```yaml
agent:
  name: pbx-agent
input:
  path: /var/log/pbx/*.log
  poll_interval: 2s
checkpoint:
  file: /usr/local/var/pbx-agent/state/checkpoint.json
outputs:
  rabbitmq:
    enabled: true
    url: amqp://guest:guest@localhost:5672/
  elasticsearch:
    enabled: true
    addresses: ["http://localhost:9200"]
```

## Monitoring

- **Metrics**: `http://localhost:2112/metrics`
- **Web UI**: `http://localhost:8088/`
- **Failed events**: `http://localhost:8088/failed`

## Troubleshooting

### Permission denied on /var/log/pbx/

```bash
sudo mkdir -p /var/log/pbx
sudo chmod 755 /var/log/pbx
```

### Port already in use

Change the port in config.yaml:

```yaml
metrics:
  addr: :2113
web:
  addr: :8089
```

### Service won't start

Check logs:
```bash
tail -50 /tmp/pbx-agent.stderr.log
```

Verify plist:
```bash
plutil -lint ~/Library/LaunchAgents/com.zinianly-aide.plist
```
