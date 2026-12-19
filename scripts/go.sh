#!/bin/sh
set -eu
if [ -n "${PANTAUHARTA_GO:-}" ]; then exec "$PANTAUHARTA_GO" "$@"; fi
if command -v go >/dev/null 2>&1; then exec go "$@"; fi
for runtime in "$HOME/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.5.darwin-arm64/bin/go" "$HOME/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.5.linux-amd64/bin/go"; do
  if [ -x "$runtime" ]; then exec "$runtime" "$@"; fi
done
printf '%s\n' 'Install Go 1.27.5+, or set PANTAUHARTA_GO to its executable.' >&2
exit 1
