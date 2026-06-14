#!/usr/bin/env bash
# Run unit tests + Docker Compose stack + API e2e smoke tests.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

export API_BASE="${API_BASE:-http://127.0.0.1:8080}"
export INTERNAL_JOB_TOKEN="${INTERNAL_JOB_TOKEN:-dev-internal-token}"

echo "=== Go unit tests ==="
(cd server && go test ./...)

echo "=== Worker unit tests (pytest) ==="
(
  cd worker
  python -m pip install -q -r requirements.txt pytest 2>/dev/null || pip install -q -r requirements.txt pytest
  PYTHONPATH=. python -m pytest tests/ -q
)

echo "=== Docker Compose up (build) ==="
docker compose up -d --build

echo "=== Waiting for API ready ==="
deadline=$((SECONDS + 120))
until curl -sf "$API_BASE/ready" >/dev/null; do
  if (( SECONDS >= deadline )); then
    echo "API not ready after 120s" >&2
    docker compose logs api worker --tail=80 >&2 || true
    exit 1
  fi
  sleep 2
done

echo "=== Go e2e smoke tests ==="
(cd server && go test -tags=e2e ./e2e/... -count=1 -v)

echo ""
echo "All tests passed."
