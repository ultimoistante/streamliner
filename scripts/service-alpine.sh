#!/usr/bin/env bash
# service-alpine.sh — Manage Streamliner as an OpenRC service (Alpine Linux).
#
# Usage: scripts/service-alpine.sh {install|uninstall|start|stop|restart|status|enable|disable}
#
# Env overrides:
#   STREAMLINER_BIN   path to binary (default: <repo>/bin/streamliner)
#   STREAMLINER_USER  user to run the service as (default: root)
#   LISTEN_ADDR       (default: :8080)
#   DATABASE_PATH     (default: <repo>/streamliner.db)

set -euo pipefail

SERVICE_NAME="streamliner"
INITD_PATH="/etc/init.d/${SERVICE_NAME}"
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

install_initd() {
    require_root
    if [[ ! -x "$BIN_PATH" ]]; then
        echo "Binary not found at $BIN_PATH — run 'make build' first." >&2
        exit 1
    fi
    cat > "$INITD_PATH" <<EOF
#!/sbin/openrc-run

name="streamliner"
description="Streamliner IPTV stream manager"

command="$BIN_PATH"
command_background="yes"
command_user="$RUN_USER"
directory="$REPO_DIR"
pidfile="/run/\${RC_SVCNAME}.pid"

export LISTEN_ADDR="$LISTEN_ADDR"
export DATABASE_PATH="$DATABASE_PATH"

depend() {
    need net
    after firewall
}
EOF
    chmod +x "$INITD_PATH"
    echo "Installed init script: $INITD_PATH"
    echo "Next: sudo scripts/service-alpine.sh enable && sudo scripts/service-alpine.sh start"
}

uninstall_initd() {
    require_root
    rc-update del "$SERVICE_NAME" default 2>/dev/null || true
    rc-service "$SERVICE_NAME" stop 2>/dev/null || true
    rm -f "$INITD_PATH"
    echo "Removed: $INITD_PATH"
}

usage() {
    echo "Usage: $0 {install|uninstall|start|stop|restart|status|enable|disable}" >&2
    exit 1
}

[[ $# -eq 1 ]] || usage

case "$1" in
    install)   install_initd ;;
    uninstall) uninstall_initd ;;
    start)     require_root; rc-service "$SERVICE_NAME" start ;;
    stop)      require_root; rc-service "$SERVICE_NAME" stop ;;
    restart)   require_root; rc-service "$SERVICE_NAME" restart ;;
    status)    rc-service "$SERVICE_NAME" status ;;
    enable)    require_root; rc-update add "$SERVICE_NAME" default ;;
    disable)   require_root; rc-update del "$SERVICE_NAME" default ;;
    *) usage ;;
esac
