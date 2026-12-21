#!/usr/bin/env bash
# One-command check for the uscreen offline license startup promise.
# Usage: bash .agents/skills/license-offline-startup-verification/run.sh
set -euo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
root="$(cd "$here/../../.." && pwd)"

# go.mod pins go 1.27.3. GOTOOLCHAIN=auto makes an older installed go fetch
# that exact toolchain into this skill's .cache (first run only; ~11s).
# The caches stay inside the skill directory so the host's GOPATH is not
# touched.
export GOTOOLCHAIN=auto
export GOPATH="$here/.cache/gopath"
export GOMODCACHE="$here/.cache/gopath/pkg/mod"
export GOCACHE="$here/.cache/gocache"
mkdir -p "$GOPATH" "$GOMODCACHE" "$GOCACHE"

cd "$root"
exec go test -count=1 -overlay "$here/overlay.json" -run '^TestFV' -v ./internal/license
