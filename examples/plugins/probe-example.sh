#!/bin/sh
set -eu
SPEC=$(cat)
URL=$(printf '%s' "$SPEC" | sed -n 's/.*"target":"\([^"]*\)".*/\1/p')
STATUS=$(curl -s -o /tmp/pk-body.$$ -w '%{http_code}' --max-time 5 "$URL")
BODY=$(head -c 4096 /tmp/pk-body.$$ 2>/dev/null || true)
rm -f /tmp/pk-body.$$
printf '{"ok":true,"vars":{"STATUS":%s,"RESPONSE_TIME":0,"BODY":"%s"}}' "$STATUS" "$(printf '%s' "$BODY" | tr -d '"' | tr '\n' ' ')"
