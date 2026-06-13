#!/usr/bin/env bash
set -euo pipefail

INSTALL_DIR=${INSTALL_DIR:-/opt/pbx-agent}
CONFIG_DIR=${CONFIG_DIR:-/etc/pbx-agent}
STATE_DIR=${STATE_DIR:-/var/lib/pbx-agent/state}
LOG_DIR=${LOG_DIR:-/var/log/pbx}
BIN=${BIN:-dist/pbx-agent-linux-amd64}

if [[ ${EUID} -ne 0 ]]; then
  echo "Run as root: sudo $0" >&2
  exit 1
fi

install -d "$INSTALL_DIR" "$CONFIG_DIR" "$STATE_DIR" "$LOG_DIR"
install -m 0755 "$BIN" "$INSTALL_DIR/pbx-agent"
if [[ ! -f "$CONFIG_DIR/config.yaml" ]]; then
  install -m 0644 configs/linux.yaml "$CONFIG_DIR/config.yaml"
fi

cat >/etc/systemd/system/pbx-agent.service <<SERVICE
[Unit]
Description=PBX Log Collection Agent
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
ExecStart=$INSTALL_DIR/pbx-agent -config $CONFIG_DIR/config.yaml
Restart=always
RestartSec=5s
User=root
WorkingDirectory=$INSTALL_DIR
LimitNOFILE=65535

[Install]
WantedBy=multi-user.target
SERVICE

systemctl daemon-reload
systemctl enable --now pbx-agent.service
systemctl status --no-pager pbx-agent.service || true
