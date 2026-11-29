#!/usr/bin/env bash
set -euo pipefail
UNIT="$HOME/.config/systemd/user/codex-usage-monitor.service"
if command -v systemctl >/dev/null 2>&1; then
  systemctl --user disable --now codex-usage-monitor.service >/dev/null 2>&1 || true
fi
rm -f "$UNIT" "$HOME/.local/bin/codex-monitor"
rm -rf "$HOME/.local/share/cinnamon/applets/codex-usage-monitor@local"
if command -v systemctl >/dev/null 2>&1; then systemctl --user daemon-reload >/dev/null 2>&1 || true; fi
echo "Removed Codex Usage Monitor. User configuration was preserved."
