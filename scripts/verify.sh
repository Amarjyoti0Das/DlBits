#!/usr/bin/env bash
set -euo pipefail

unformatted="$(gofmt -l .)"
if [ -n "${unformatted}" ]; then
  printf 'gofmt required for:\n%s\n' "${unformatted}" >&2
  exit 1
fi

go vet ./...
go run ./cmd/hygiene
go test -race ./...
tmp_build_dir="$(mktemp -d)"
trap 'rm -rf "${tmp_build_dir}"' EXIT
go build -o "${tmp_build_dir}/" ./...
go install ./cmd/dlbits ./cmd/dlb
