#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
GOTOOLCHAIN=local go test overlay_position.go overlay_position_test.go -v
GOTOOLCHAIN=local go test ./internal/config ./internal/models ./internal/hotkey ./internal/paste -run 'TestOfflineDefaults|TestNetworkInstallDisabled|TestGuardedChunks|TestLocalChords' -v
