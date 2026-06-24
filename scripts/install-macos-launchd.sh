#!/usr/bin/env bash
set -euo pipefail

INSTALL_DIR=${INSTALL_DIR:-/usr/local/opt/pbx-agent}
CONFIG_DIR=${CONFIG_DIR:-/usr/local/etc/pbx-agent}
STATE_DIR=${STATE_DIR:-/usr/local/var/pbx-agent/state}
LOG_DIR=${LOG_DIR:-/var/log/pbx}
BIN=${BIN:-dist/pbx-agent-darwin-arm64}

# Auto-detect architecture
if [[ "$(uname -m)" == "x86_64" ]]; then
  BIN=${BIN:-dist/pbx-agent-darwin-amd64}
fi

if [[ ! -f "$BIN" ]]; then
  echo "Binary not found: $BIN" >&2
  echo "Run 'make cross' first or set BIN to the correct path." >&2
  exit 1
fi

install -d "$INSTALL_DIR" "$CONFIG_DIR" "$STATE_DIR" "$LOG_DIR"
install -m 0755 "$BIN" "$INSTALL_DIR/pbx-agent"
if [[ ! -f "$CONFIG_DIR/config.yaml" ]]; then
  install -m 0644 configs/macos.yaml "$CONFIG_DIR/config.yaml"
fi

PLIST_PATH="$HOME/Library/LaunchAgents/com.zinianly-aide.plist"

cat >"$PLIST_PATH" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key>
  <string>com.zinianly-aide.pbx-agent</string>
  <key>ProgramArguments</key>
  <array>
    <string>$INSTALL_DIR/pbx-agent</string>
    <string>-config</string>
    <string>$CONFIG_DIR/config.yaml</string>
  </array>
  <key>RunAtLoad</key>
  <true/>
  <key>KeepAlive</key>
  <true/>
  <key>StandardOutPath</key>
  <string>/tmp/pbx-agent.stdout.log</string>
  <key>StandardErrorPath</key>
  <string>/tmp/pbx-agent.stderr.log</string>
  <key>WorkingDirectory</key>
  <string>$INSTALL_DIR</string>
</dict>
</plist>
PLIST

launchctl unload "$PLIST_PATH" 2>/dev/null || true
launchctl load "$PLIST_PATH"
echo "pbx-agent installed and started via launchd"
echo "Logs: /tmp/pbx-agent.{stdout,stderr}.log"
echo "Stop:  launchctl unload $PLIST_PATH"
echo "Start: launchctl load $PLIST_PATH"
