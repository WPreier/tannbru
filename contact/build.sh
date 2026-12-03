#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
go mod tidy
go build -ldflags "-X main.Version=$(tr -d '\r\n' < ../VERSION 2>/dev/null || echo dev)" -o tannbru-contact .
echo "built ./tannbru-contact"
./tannbru-contact -h 2>/dev/null || true
