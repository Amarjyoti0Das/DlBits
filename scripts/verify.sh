#!/usr/bin/env bash
set -euo pipefail

export GOTOOLCHAIN=auto

unformatted="$(gofmt -l .)"
if [ -n "${unformatted}" ]; then
  printf 'gofmt required for:\n%s\n' "${unformatted}" >&2
  exit 1
fi

go run ./cmd/genapi --check
golangci-lint run ./...
go test -race ./...

tmp_build_dir="$(mktemp -d)"
trap 'rm -rf "${tmp_build_dir}"' EXIT
go build -o "${tmp_build_dir}/" ./...

if command -v flutter >/dev/null 2>&1 && [ -f app/pubspec.yaml ]; then
  (cd app && flutter analyze --no-pub && flutter test --no-pub)
fi
