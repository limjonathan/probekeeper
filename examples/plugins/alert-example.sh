#!/bin/sh
set -eu
PAYLOAD=$(cat)
echo "[probekeeper alert] $PAYLOAD" >&2
exit 0
