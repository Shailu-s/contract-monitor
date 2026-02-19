# Contract Change Monitor

Multi-chain monitor that notifies subscribers when watched contracts (or their dependencies) have proxy upgrades, admin changes, or role grants/revokes.

## Events indexed (MVP)

| Event             | Source                          | Meaning                |
|------------------|----------------------------------|------------------------|
| `Upgraded(address)` | ERC1967 / TransparentUpgradeableProxy | Implementation changed |
| `AdminChanged(address,address)` | TransparentUpgradeableProxy | Admin key changed     |
| `RoleGranted(bytes32,address,address)` | AccessControl | New role granted       |
| `RoleRevoked(bytes32,address,address)` | AccessControl | Role revoked           |

All events are keyed by `(chain_id, contract_address)`. Alerts are delivered via **webhook** (MVP).

## Quick start

1. Install dependencies and build (requires CGO for SQLite):

   ```bash
   go mod tidy
   go build -o bin/monitor ./cmd/monitor
   ```

2. Copy config and set RPC URLs (Ethereum + Polygon):

   ```bash
   cp configs/config.example.yaml configs/config.yaml
   export ETHEREUM_RPC_URL="https://mainnet.infura.io/v3/YOUR_KEY"
   export POLYGON_RPC_URL="https://polygon-mainnet.infura.io/v3/YOUR_KEY"
   ```

3. Create data dir and run:

   ```bash
   mkdir -p data
   go build -o bin/monitor ./cmd/monitor
   CONFIG=configs/config.yaml ./bin/monitor
   ```

4. Register a subscriber and watch a contract:

   ```bash
   # Create subscriber (webhook URL)
   curl -X POST http://localhost:8085/subscribers \
     -H "Content-Type: application/json" \
     -d '{"webhook_url":"https://your-server.com/webhook","event_filter":""}'
   # → {"id":1}

   # Watch a contract (chain_id: 1 = Ethereum, 137 = Polygon)
   curl -X POST http://localhost:8085/watches \
     -H "Content-Type: application/json" \
     -d '{"subscriber_id":1,"chain_id":1,"contract_address":"0x..."}'
   ```

When an `Upgraded`, `AdminChanged`, `RoleGranted`, or `RoleRevoked` event is emitted by a watched contract, the service POSTs a JSON payload to the subscriber’s webhook:

```json
{
  "chain_id": 1,
  "contract": "abc...",
  "event_name": "Upgraded",
  "tx_hash": "0x...",
  "block_number": 12345678,
  "log_index": 42
}
```

## Config

- **chains**: List of `chain_id`, `name`, `rpc_url`, optional `start_block`. Use env in `rpc_url`: `${ETHEREUM_RPC_URL}`, `${POLYGON_RPC_URL}`.
- **indexer**: `poll_interval`, `batch_size`, `delivery_workers`, `webhook_timeout`, `webhook_max_retries`.
- **database**: SQLite by default (`driver: sqlite3`, `dsn: ./data/monitor.db`).

Use env vars in YAML (e.g. `${ETH_RPC_URL}`); the process expands them at load time.

## API

- `GET /health` — Liveness.
- `POST /subscribers` — Body: `webhook_url` (required), `event_filter` (optional, comma-separated event names), `meta` (optional).
- `POST /watches` — Body: `subscriber_id`, `chain_id`, `contract_address`, optional `event_filter`.

## Project layout

- `cmd/monitor` — Entrypoint; starts per-chain indexers, delivery workers, and HTTP server.
- `internal/config` — YAML config load and validation.
- `internal/events` — Event signatures (topic0) for Upgraded, AdminChanged, RoleGranted, RoleRevoked (and BeaconUpgraded).
- `internal/store` — DB schema and access: subscribers, watched_contracts, indexed_blocks (checkpoint), alert_deliveries.
- `internal/indexer` — Per-chain log polling (FilterLogs), watcher matching, enqueue deliveries (idempotent).
- `internal/delivery` — Webhook worker: poll pending, POST JSON, mark delivered/failed with retries.

## Extending

- **More events**: Add topic hashes in `internal/events/signatures.go` and include in indexer topics.
- **More chains**: Add entries under `chains` in config.
- **Slack/Discord/email**: Add delivery backends in `internal/delivery` and subscriber fields (e.g. `slack_webhook_url`).
