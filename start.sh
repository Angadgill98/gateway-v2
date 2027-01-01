#!/bin/bash

ROOT_DIR="$(cd "$(dirname "$0")" && pwd)"

ENGINE_PID=""
BACKEND_PID=""
FRONTEND_PID=""

cleanup() {
    echo "Stopping all services..."

    for pid in "$FRONTEND_PID" "$BACKEND_PID" "$ENGINE_PID"; do
        if [ -n "$pid" ]; then
            kill "$pid" 2>/dev/null
        fi
    done

    wait 2>/dev/null
}

trap cleanup EXIT INT TERM

# Start Engine
cd "$ROOT_DIR/engine" || exit 1
air &
ENGINE_PID=$!

# Wait for Engine
echo "Waiting for engine to start..."

until curl -fsS http://localhost:8081/health >/dev/null 2>&1; do
    if ! kill -0 "$ENGINE_PID" 2>/dev/null; then
        echo "Engine process exited unexpectedly"
        exit 1
    fi

    sleep 1
done

echo "Engine is ready!"

# Start Backend
cd "$ROOT_DIR/backend" || exit 1
air &
BACKEND_PID=$!

# Start Frontend
cd "$ROOT_DIR/frontend" || exit 1
npm run dev &
FRONTEND_PID=$!

wait