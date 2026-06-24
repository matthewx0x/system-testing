#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

if ! command -v npx >/dev/null 2>&1; then
  echo "npx is required (Node.js 18+)." >&2
  exit 1
fi

echo "Linting api/openapi.yaml..."
npx --yes @redocly/cli@1 lint --config api/redocly.yaml api/openapi.yaml

echo "Linting api/user-svc-internal.yaml..."
npx --yes @redocly/cli@1 lint --config api/redocly.yaml api/user-svc-internal.yaml

echo "OpenAPI specs are valid."
