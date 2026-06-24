#!/usr/bin/env sh
set -eu
mkdir -p dist
GOOS=windows GOARCH=amd64 go build -o dist/pbx-agent-windows-amd64.exe ./cmd/pbx-agent
GOOS=linux GOARCH=amd64 go build -o dist/pbx-agent-linux-amd64 ./cmd/pbx-agent
GOOS=darwin GOARCH=amd64 go build -o dist/pbx-agent-darwin-amd64 ./cmd/pbx-agent
GOOS=darwin GOARCH=arm64 go build -o dist/pbx-agent-darwin-arm64 ./cmd/pbx-agent
