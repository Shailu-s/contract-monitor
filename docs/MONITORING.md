# How to Monitor a Contract

## 1. Set RPC URLs and run the monitor

```bash
export ETHEREUM_RPC_URL="https://mainnet.infura.io/v3/YOUR_KEY"
export POLYGON_RPC_URL="https://polygon-mainnet.infura.io/v3/YOUR_KEY"

# Optional: use Polygon secondary
# export POLYGON_RPC_URL="https://polygon-mainnet.g.alchemy.com/v2/YOUR_KEY"

cp configs/config.example.yaml configs/config.yaml   # if not done yet
go mod tidy
go build -o bin/monitor ./cmd/monitor
mkdir -p data
CONFIG=configs/config.yaml ./bin/monitor
```

The server listens on `http://localhost:8085` by default.

## 2. Create a subscriber (webhook)

Each subscriber has a **webhook URL** where alerts are POSTed as JSON.

```bash
curl -X POST http://localhost:8085/subscribers \
  -H "Content-Type: application/json" \
  -d '{
    "webhook_url": "https://your-server.com/webhook",
    "event_filter": "",
    "meta": "optional label"
  }'
```

Response: `{"id":1}` — use this `id` in the next step.

- **event_filter**: optional. Leave `""` for all events, or comma-separated: `"Upgraded,AdminChanged,RoleGranted"` to get only those.

## 3. Watch a contract

Add a watch for a specific (chain, contract) for that subscriber.

```bash
# Ethereum mainnet (chain_id = 1)
curl -X POST http://localhost:8085/watches \
  -H "Content-Type: application/json" \
  -d '{
    "subscriber_id": 1,
    "chain_id": 1,
    "contract_address": "0xYourContractAddress",
    "event_filter": ""
  }'

# Polygon (chain_id = 137)
curl -X POST http://localhost:8085/watches \
  -H "Content-Type: application/json" \
  -d '{
    "subscriber_id": 1,
    "chain_id": 137,
    "contract_address": "0x794a61358D6845594F94dc1DB02A252b5b4814aD",
    "event_filter": ""
  }'
```

- **chain_id**: `1` = Ethereum, `137` = Polygon.
- **contract_address**: any valid address (with or without `0x`).
- **event_filter**: optional; leave `""` for all indexed events (Upgraded, AdminChanged, RoleGranted, RoleRevoked).

You can add multiple watches (different contracts or chains) for the same subscriber.

## 4. What you get

When the indexed contract emits one of:

- `Upgraded(address)` (implementation changed)
- `AdminChanged(address,address)` (admin changed)
- `RoleGranted(bytes32,address,address)`
- `RoleRevoked(bytes32,address,address)`

the monitor POSTs a JSON body to your webhook:

```json
{
  "chain_id": 137,
  "contract": "794a61358d6845594f94dc1db02a252b5b4814ad",
  "event_name": "Upgraded",
  "tx_hash": "0x...",
  "block_number": 62000123,
  "log_index": 5
}
```

## 5. Testing the webhook locally

To capture alerts on your machine:

```bash
# Terminal 1: start monitor (with RPC env vars set)
CONFIG=configs/config.yaml ./bin/monitor

# Terminal 2: simple receiver on port 9999 (prints every POST body)
while true; do echo "---"; nc -l -p 9999; done
```

Then create a subscriber with `"webhook_url": "http://YOUR_IP:9999"` (use your machine’s LAN IP if the monitor runs elsewhere). Or use a public test endpoint (e.g. webhook.site) and use that URL as `webhook_url`.

## 6. Config: start block and speed

In `configs/config.yaml` (or your config file):

- **start_block**: per chain. Use `0` to index from genesis (slow for Ethereum). Use a recent block number for faster first sync (e.g. Ethereum `21650000`, Polygon `62000000`).
- **indexer.poll_interval**: how often each chain is polled (e.g. `15s`).
- **indexer.batch_size**: blocks per request (e.g. `500` for quicker catch-up, `2000` for normal).

After the first run, the checkpoint is stored in the DB; the next run continues from the last block.

## 7. Chain IDs reference

| Chain   | chain_id |
|--------|----------|
| Ethereum | 1       |
| Polygon  | 137     |

## 8. Optional: event filter per watch

You can restrict a single watch to certain events:

```json
{
  "subscriber_id": 1,
  "chain_id": 137,
  "contract_address": "0x...",
  "event_filter": "Upgraded,AdminChanged"
}
```

Only `Upgraded` and `AdminChanged` from that contract will trigger alerts for this watch.
