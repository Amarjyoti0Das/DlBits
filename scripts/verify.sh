#!/usr/bin/env bash
set -euo pipefail

unformatted="$(gofmt -l .)"
if [ -n "${unformatted}" ]; then
  printf 'gofmt required for:\n%s\n' "${unformatted}" >&2
  exit 1
fi

bash -n scripts/*.sh scripts/bootstrap/*.sh
if command -v node >/dev/null 2>&1; then
  for js in internal/server/webui/*.js browser/*.js; do
    [ -f "${js}" ] && node --check "${js}"
  done
fi
go vet ./...
if command -v golangci-lint >/dev/null 2>&1; then
  golangci-lint run
fi
go run ./entry/apigen --check
go run ./entry/hygiene
go test -race ./...
tmp_build_dir="$(mktemp -d)"
trap 'rm -rf "${tmp_build_dir}"' EXIT
go build -o "${tmp_build_dir}/" ./...
