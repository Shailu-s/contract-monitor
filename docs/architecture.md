# Contract Change Monitor — Architecture

## Goal

Notify subscribers when a watched contract (or its dependency) has a proxy upgrade, admin change, or role grant/revoke so teams can react to dependency or governance changes.

## Data model

- **subscribers**: Webhook URL, optional event_filter (comma-separated), meta.
- **watched_contracts**: (subscriber_id, chain_id, contract_address), optional per-watch event_filter.
- **indexed_blocks**: Per-chain checkpoint (block_number) for reorg-safe, resumable indexing.
- **alert_deliveries**: One row per (chain_id, contract_address, tx_hash, log_index) — idempotent; status pending/delivered/failed, retry_count for webhook retries.

Alerts are keyed by (subscriber_id, chain_id, contract_address). Event filter can limit to e.g. only `Upgraded` and `RoleGranted`.

## Flow

1. **Indexer (per chain)**  
   - Poll from checkpoint to latest block in batches.  
   - Query `watched_contracts` for this chain to get contract addresses.  
   - `FilterLogs` with addresses and topic0 list (Upgraded, AdminChanged, RoleGranted, RoleRevoked).  
   - For each log: resolve watchers for (chain_id, contract_address), apply event_filter, enqueue one delivery per (subscriber, event) with JSON payload.  
   - Advance checkpoint only after successful process of range (reorg-safe: reprocess same range if needed).

2. **Delivery worker(s)**  
   - Poll `alert_deliveries` where status = pending.  
   - POST payload to subscriber webhook.  
   - On 2xx: mark delivered.  
   - On failure: increment retry_count; if retry_count < max_retries leave pending, else mark failed.

3. **HTTP API**  
   - Add subscriber (webhook_url, optional event_filter).  
   - Add watch (subscriber_id, chain_id, contract_address, optional event_filter).  
   - Health check.

## Multi-chain

One indexer goroutine per chain. Each chain has its own checkpoint. All events stored with `chain_id`; alerts keyed by (subscriber_id, chain_id, contract_address).

## MVP scope

- Chains: Ethereum (1), Base (8453).  
- Events: Upgraded, AdminChanged, RoleGranted, RoleRevoked.  
- Delivery: Webhook only.  
- DB: SQLite.

Later: BeaconUpgraded, custom param-change events, Slack/Discord/email, more chains.
