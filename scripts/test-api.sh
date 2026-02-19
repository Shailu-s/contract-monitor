#!/usr/bin/env bash
# Test the monitor API (monitor must already be running on default port 8085).
# Usage: ./scripts/test-api.sh [BASE_URL]
# Example: ./scripts/test-api.sh http://localhost:8085

set -e
BASE="${1:-http://localhost:8085}"

echo "=== Health ==="
curl -s "$BASE/health" | head -1
echo ""

echo "=== Add subscriber ==="
SUB="$(curl -s -X POST "$BASE/subscribers" -H "Content-Type: application/json" \
  -d '{"webhook_url":"https://example.com/webhook","event_filter":""}')"
echo "$SUB"
SUB_ID="$(echo "$SUB" | sed -n 's/.*"id": *\([0-9]*\).*/\1/p')"
if [[ -z "$SUB_ID" ]]; then
  echo "Failed to get subscriber id" >&2
  exit 1
fi
echo "Subscriber ID: $SUB_ID"

echo "=== Add watch (Polygon Aave V3 Pool) ==="
curl -s -X POST "$BASE/watches" -H "Content-Type: application/json" \
  -d "{\"subscriber_id\":$SUB_ID,\"chain_id\":137,\"contract_address\":\"0x794a61358D6845594F94dc1DB02A252b5b4814aD\",\"event_filter\":\"\"}"
echo ""

echo "=== Add watch (Ethereum – use any proxy address) ==="
curl -s -X POST "$BASE/watches" -H "Content-Type: application/json" \
  -d "{\"subscriber_id\":$SUB_ID,\"chain_id\":1,\"contract_address\":\"0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48\",\"event_filter\":\"\"}"
echo ""

echo "Done. Alerts will POST to the webhook when the contracts emit Upgraded/AdminChanged/RoleGranted/RoleRevoked."
