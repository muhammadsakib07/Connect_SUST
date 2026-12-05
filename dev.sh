#!/usr/bin/env bash
set -Eeuo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BACKEND_PORT="${BACKEND_PORT:-8080}"
FRONTEND_PORT="${FRONTEND_PORT:-5173}"
BACKEND_PID=""
FRONTEND_PID=""

# Refuse to start if a port is taken, and say who is holding it.
for port in "$BACKEND_PORT" "$FRONTEND_PORT"; do
    if [ -n "$(ss -ltnH "sport = :$port")" ]; then
        echo "Port $port is already in use by:"
        ss -ltnpH "sport = :$port"
        echo "Stop that process (kill <pid>) and run ./dev.sh again."
        exit 1
    fi
done

cleanup() {
    trap - EXIT INT TERM
    echo ""
    echo "Stopping ConnectSUST servers..."

    # Each server runs in its own process group, so one kill stops the
    # whole tree (go run + the compiled api, or npm + node).
    [ -n "$BACKEND_PID" ] && kill -TERM -- "-$BACKEND_PID" 2>/dev/null || true
    [ -n "$FRONTEND_PID" ] && kill -TERM -- "-$FRONTEND_PID" 2>/dev/null || true
    wait 2>/dev/null || true

    echo "Servers stopped."
}

trap cleanup EXIT INT TERM

echo "=================================="
echo " Starting ConnectSUST Development"
echo "=================================="

setsid bash -c 'cd "$1/backend" && echo "Starting Go backend..." && exec go run ./cmd/api' _ "$ROOT_DIR" &
BACKEND_PID=$!

setsid bash -c 'cd "$1/frontend" && echo "Starting React frontend..." && exec npm run dev' _ "$ROOT_DIR" &
FRONTEND_PID=$!

echo ""
echo "Backend:  http://localhost:$BACKEND_PORT"
echo "Frontend: http://localhost:$FRONTEND_PORT"
echo ""
echo "Press CTRL+C to stop both servers."

wait -n "$BACKEND_PID" "$FRONTEND_PID" || true
