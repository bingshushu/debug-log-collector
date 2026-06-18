#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

docker compose up -d --build

echo "Debug log collector running at http://127.0.0.1:7242"
echo "LAN access: http://<this-mac-lan-ip>:7242"
echo "Health check: curl http://127.0.0.1:7242/health"
