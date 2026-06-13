#!/usr/bin/env bash
set -euo pipefail

REMOVE_DATA=${REMOVE_DATA:-false}

if [[ ${EUID} -ne 0 ]]; then
  echo "Run as root: sudo $0" >&2
  exit 1
fi

systemctl disable --now pbx-agent.service 2>/dev/null || true
rm -f /etc/systemd/system/pbx-agent.service
systemctl daemon-reload

if [[ "$REMOVE_DATA" == "true" ]]; then
  rm -rf /opt/pbx-agent /etc/pbx-agent /var/lib/pbx-agent
fi

echo "PBX Agent systemd service uninstalled."
