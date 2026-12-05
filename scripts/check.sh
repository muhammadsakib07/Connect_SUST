#!/usr/bin/env bash
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"

echo "1/6 no secrets tracked"
leaked=$(git ls-files | grep -E '(^|/)\.env' | grep -v '\.example$' || true)
[ -z "$leaked" ] || { echo "FAIL: env file is tracked: $leaked"; exit 1; }

cd backend
echo "2/6 gofmt"
bad=$(gofmt -l .)
[ -z "$bad" ] || { echo "FAIL gofmt on:"; echo "$bad"; exit 1; }

echo "3/6 go vet";   go vet ./...
echo "4/6 go build"; go build ./...
echo "5/6 go test";  go test ./...

cd ../frontend
echo "6/6 npm run build"; npm run build --silent

echo "ALL CHECKS PASSED"
