#!/bin/sh
# Explicit local acceptance: compile first, then deny external networking for
# the test process. The negative TCP probe must fail with EPERM/EACCES.
set -eu
project_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
if [ "$(uname -s)" != Darwin ] || [ "$(uname -m)" != arm64 ]; then
  echo 'M14 offline acceptance requires the declared Darwin ARM64 host' >&2
  exit 2
fi
cd "$project_root"
run_dir=$(mktemp -d "${TMPDIR:-/tmp}/quorumkv-m14-offline.XXXXXX")
cleanup() {
  rm -f "$run_dir/node.test"
  rmdir "$run_dir"
}
trap cleanup EXIT HUP INT TERM
export GOMAXPROCS=2 GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
export GOCACHE="${GOCACHE:-/tmp/quorumkv-go-cache}"
go test -c -p=1 -o "$run_dir/node.test" ./internal/node
cd "$project_root/internal/node"
QUORUMKV_OFFLINE_ACCEPTANCE=1 /usr/bin/sandbox-exec \
  -f "$project_root/examples/m14/offline.sb" \
  "$run_dir/node.test" -test.run '^TestM14OfflineIntegrationUnderDeniedExternalNetwork$' \
  -test.count=1 -test.v -test.timeout=30s
