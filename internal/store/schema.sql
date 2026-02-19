-- Contract Change Monitor — schema
-- Tables: subscribers, watched_contracts, indexed_blocks (checkpoint), alert_deliveries (idempotent + retries)

-- Subscriber: receives alerts (MVP: webhook URL only)
CREATE TABLE IF NOT EXISTS subscribers (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  created_at TEXT NOT NULL DEFAULT (datetime('now')),
  webhook_url TEXT,
  event_filter TEXT,
  meta TEXT
);

-- Watched contract: (subscriber_id, chain_id, contract_address). Optional event_filter per watch.
CREATE TABLE IF NOT EXISTS watched_contracts (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  subscriber_id INTEGER NOT NULL,
  chain_id INTEGER NOT NULL,
  contract_address TEXT NOT NULL,
  event_filter TEXT,
  created_at TEXT NOT NULL DEFAULT (datetime('now')),
  UNIQUE(subscriber_id, chain_id, contract_address),
  FOREIGN KEY (subscriber_id) REFERENCES subscribers(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_watched_chain_contract ON watched_contracts(chain_id, contract_address);

-- Per-chain checkpoint for reorg-safe indexing
CREATE TABLE IF NOT EXISTS indexed_blocks (
  chain_id INTEGER NOT NULL PRIMARY KEY,
  block_number INTEGER NOT NULL,
  updated_at TEXT NOT NULL DEFAULT (datetime('now'))
);

-- Alert delivery: idempotent by (chain_id, contract_address, tx_hash, log_index). Retries via status.
CREATE TABLE IF NOT EXISTS alert_deliveries (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  subscriber_id INTEGER NOT NULL,
  chain_id INTEGER NOT NULL,
  contract_address TEXT NOT NULL,
  event_name TEXT NOT NULL,
  tx_hash TEXT NOT NULL,
  block_number INTEGER NOT NULL,
  log_index INTEGER NOT NULL,
  payload TEXT NOT NULL,
  status TEXT NOT NULL DEFAULT 'pending',
  retry_count INTEGER NOT NULL DEFAULT 0,
  last_error TEXT,
  created_at TEXT NOT NULL DEFAULT (datetime('now')),
  delivered_at TEXT,
  UNIQUE(chain_id, contract_address, tx_hash, log_index),
  FOREIGN KEY (subscriber_id) REFERENCES subscribers(id)
);

CREATE INDEX IF NOT EXISTS idx_alert_deliveries_pending ON alert_deliveries(status) WHERE status = 'pending';
