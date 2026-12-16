#!/usr/bin/env bash
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root"

if ! command -v golangci-lint >/dev/null 2>&1; then
	echo "golangci-lint is not installed: https://golangci-lint.run/usage/install/" >&2
	exit 1
fi

status=0
while IFS= read -r modfile; do
	dir="$(dirname "$modfile")"
	echo "==> lint $dir"
	if ! (cd "$dir" && golangci-lint run ./...); then
		status=1
	fi
done < <(find . -name go.mod -not -path './node_modules/*' -not -path './dist/*' | sort)

exit "$status"
