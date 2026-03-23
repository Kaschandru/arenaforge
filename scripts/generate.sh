#!/usr/bin/env bash
set -euo pipefail

echo "==> Running code generation..."

# sqlc — type-safe SQL (uncomment when sqlc.yaml is configured)
# cd apps/api && sqlc generate && cd ../..

# OpenAPI client (uncomment when spec is ready)
# npx @openapitools/openapi-generator-cli generate \
#   -i docs/api/openapi.yaml \
#   -g typescript-axios \
#   -o apps/web/src/shared/generated

echo "==> Generation complete."
