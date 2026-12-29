#!/bin/sh
set -eu

repo_root=$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)
cd "$repo_root"

fail() {
  printf 'docker runtime resources test failed: %s\n' "$1" >&2
  exit 1
}

assert_line() {
  file=$1
  line=$2
  tr -d '\r' < "$file" | grep -Fqx "$line" || fail "$file is missing: $line"
}

assert_count() {
  file=$1
  line=$2
  expected=$3
  actual=$(tr -d '\r' < "$file" | grep -Fxc "$line" || true)
  [ "$actual" -eq "$expected" ] || fail "$file has $actual occurrences of '$line', expected $expected"
}

test -s backend/resources/model-pricing/model_prices_and_context_window.json || \
  fail 'fallback pricing data is missing or empty'

assert_line Dockerfile 'ENV NODE_OPTIONS=--max-old-space-size=2048'
# The standalone deployment builder uses the production i18n compiler.
assert_line deploy/Dockerfile 'ENV NODE_OPTIONS=--max-old-space-size=4096'
for dockerfile in Dockerfile deploy/Dockerfile Dockerfile.goreleaser; do
  assert_line "$dockerfile" 'RUN mkdir -p /app/data && chown -R sub2api:sub2api /app'
done
assert_line Dockerfile 'COPY --from=chat-builder /output/chat ./internal/web/dist/chat'
assert_line Dockerfile.goreleaser 'COPY --chown=sub2api:sub2api backend/resources /app/resources'
assert_line deploy/Dockerfile 'COPY --from=backend-builder --chown=sub2api:sub2api /app/backend/resources /app/resources'
assert_count .goreleaser.yaml '      - backend/resources' 4
assert_count .goreleaser.simple.yaml '      - backend/resources' 1

printf 'docker runtime resources test passed\n'
