#!/bin/sh
# Download Go modules through the Socket Firewall, prove nothing bypassed it, then vet and test.
# Runs inside golang:1.27 on a Buildkite Elastic CI Stack agent in the CI VPC.
set -eu

# Agents booted after the Go route was added export GOPROXY; fall back to the firewall URL.
export GOPROXY="${GOPROXY:-${SOCKET_FIREWALL_URL:?SOCKET_FIREWALL_URL is not set on this agent}/go}"
export GOTOOLCHAIN=local      # never download a Go toolchain
export GOFLAGS=-mod=readonly  # go.mod/go.sum must already be complete

echo "--- :socket: Go module proxy"
go env GOPROXY GOSUMDB

echo "--- :go: go mod download"
if ! go mod download -x > go-mod.log 2>&1; then
  cat go-mod.log
  if grep -qiE "403|blocked" go-mod.log; then
    echo "^^^ +++"
    echo ":no_entry: Socket Firewall blocked a Go module:"
    grep -iE "403|blocked" go-mod.log | head -5
  fi
  exit 1
fi

grep -E "^# get " go-mod.log | head -20
via_firewall=$(grep -cE "^# get https://socket-firewall\.ci\.internal/go/" go-mod.log || true)
direct=$(grep -cE "^# get https://proxy\.golang\.org/" go-mod.log || true)
echo "Module fetches via Socket Firewall: ${via_firewall}; direct to proxy.golang.org: ${direct}"
if [ "$direct" -ne 0 ] || [ "$via_firewall" -eq 0 ]; then
  echo "^^^ +++"
  echo ":warning: some Go modules did not go through the Socket Firewall"
  exit 1
fi

echo "--- :go: go vet"
go vet ./...

echo "--- :test_tube: go test"
go test -v ./...
