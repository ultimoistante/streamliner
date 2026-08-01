#!/usr/bin/env bash
# service-debian.sh — Manage Streamliner as a systemd service (Debian/Ubuntu
# and other systemd-based distros).
#
# Usage: scripts/service-debian.sh {install|uninstall|start|stop|restart|status|enable|disable}
#
# Env overrides:
#   STREAMLINER_BIN   path to binary (default: <repo>/bin/streamliner)
#   STREAMLINER_USER  user to run the service as (default: root)
#   LISTEN_ADDR       (default: :8080)
#   DATABASE_PATH     (default: <repo>/streamliner.db)

set -euo pipefail

SERVICE_NAME="streamliner"
UNIT_PATH="/etc/systemd/system/${SERVICE_NAME}.service"
REPO_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BIN_PATH="${STREAMLINER_BIN:-$REPO_DIR/bin/streamliner}"
RUN_USER="${STREAMLINER_USER:-root}"
LISTEN_ADDR="${LISTEN_ADDR:-:8080}"
DATABASE_PATH="${DATABASE_PATH:-$REPO_DIR/streamliner.db}"

require_root() {
    if [[ $EUID -ne 0 ]]; then
        echo "This action requires root — re-run with sudo." >&2
        exit 1
    fi
}

install_unit() {
    require_root
    if [[ ! -x "$BIN_PATH" ]]; then
        echo "Binary not found at $BIN_PATH — run 'make build' first." >&2
        exit 1
    fi
    cat > "$UNIT_PATH" <<EOF
[Unit]
Description=Streamliner IPTV stream manager
After=network.target

[Service]
Type=simple
User=$RUN_USER
WorkingDirectory=$REPO_DIR
ExecStart=$BIN_PATH
Environment=LISTEN_ADDR=$LISTEN_ADDR
Environment=DATABASE_PATH=$DATABASE_PATH
Restart=on-failure
RestartSec=3

[Install]
WantedBy=multi-user.target
EOF
    systemctl daemon-reload
    echo "Installed unit: $UNIT_PATH"
    echo "Next: sudo scripts/service-debian.sh enable && sudo scripts/service-debian.sh start"
}

uninstall_unit() {
    require_root
    systemctl disable --now "$SERVICE_NAME" 2>/dev/null || true
    rm -f "$UNIT_PATH"
    systemctl daemon-reload
    echo "Removed: $UNIT_PATH"
}

usage() {
    echo "Usage: $0 {install|uninstall|start|stop|restart|status|enable|disable}" >&2
    exit 1
}

[[ $# -eq 1 ]] || usage

case "$1" in
    install)   install_unit ;;
    uninstall) uninstall_unit ;;
    start)     require_root; systemctl start "$SERVICE_NAME" ;;
    stop)      require_root; systemctl stop "$SERVICE_NAME" ;;
    restart)   require_root; systemctl restart "$SERVICE_NAME" ;;
    status)    systemctl status "$SERVICE_NAME" ;;
    enable)    require_root; systemctl enable "$SERVICE_NAME" ;;
    disable)   require_root; systemctl disable "$SERVICE_NAME" ;;
    *) usage ;;
esac
