#!/bin/sh
set -eu
sh scripts/go.sh test -race ./...
sh scripts/go.sh vet ./...
sh scripts/go.sh run ./cmd/catalog-import data/catalog.json
mkdir -p .build
CGO_ENABLED=0 sh scripts/go.sh build -trimpath -o .build/pantauharta .
