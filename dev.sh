#!/usr/bin/env bash

set -Eeuo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

echo "=================================="
echo " Starting ConnectSUST Development"
echo "=================================="

cleanup() {
    echo ""
    echo "Stopping ConnectSUST servers..."

    kill "$BACKEND_PID" "$FRONTEND_PID" 2>/dev/null || true

    wait "$BACKEND_PID" "$FRONTEND_PID" 2>/dev/null || true

    echo "Servers stopped."
}

trap cleanup EXIT INT TERM

# Start Go backend
(
    cd "$ROOT_DIR/backend"
    echo "Starting Go backend..."
    go run ./cmd/api
) &

BACKEND_PID=$!

# Start React frontend
(
    cd "$ROOT_DIR/frontend"
    echo "Starting React frontend..."
    npm run dev
) &

FRONTEND_PID=$!

echo ""
echo "Backend:  http://localhost:8080"
echo "Frontend: http://localhost:5173"
echo ""
echo "Press CTRL+C to stop both servers."

wait -n "$BACKEND_PID" "$FRONTEND_PID" || true
