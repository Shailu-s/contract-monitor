#!/usr/bin/env bash
# Run the monitor with Ethereum + Polygon RPC URLs from env.
# Usage:
#   export ETHEREUM_RPC_URL=https://mainnet.infura.io/v3/YOUR_KEY
#   export POLYGON_RPC_URL=https://polygon-mainnet.infura.io/v3/YOUR_KEY
#   ./scripts/run.sh

set -e
cd "$(dirname "$0")/.."

if [[ -z "$ETHEREUM_RPC_URL" ]] || [[ -z "$POLYGON_RPC_URL" ]]; then
  echo "Set ETHEREUM_RPC_URL and POLYGON_RPC_URL" >&2
  exit 1
fi

# Use config that references these env vars
export CONFIG="${CONFIG:-configs/config.yaml}"
if [[ ! -f "$CONFIG" ]]; then
  cp configs/config.example.yaml configs/config.yaml 2>/dev/null || true
  export CONFIG=configs/config.yaml
fi
# Optional: Polygon secondary
# export POLYGON_RPC_URL_SECONDARY=...

mkdir -p data
go build -o bin/monitor ./cmd/monitor
exec ./bin/monitor
