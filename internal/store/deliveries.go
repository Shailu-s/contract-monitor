package store

import (
	"context"
	"database/sql"
	"fmt"
)

const (
	StatusPending   = "pending"
	StatusDelivered = "delivered"
	StatusFailed    = "failed"
)

// EnqueueDelivery inserts a delivery row. Idempotent: UNIQUE(chain_id, contract_address, tx_hash, log_index).
func EnqueueDelivery(ctx context.Context, db *sql.DB, subscriberID, chainID int64, contractAddr, eventName, txHash string, blockNumber, logIndex int64, payload string) error {
	_, err := db.ExecContext(ctx, `
		INSERT INTO alert_deliveries (subscriber_id, chain_id, contract_address, event_name, tx_hash, block_number, log_index, payload, status)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(chain_id, contract_address, tx_hash, log_index) DO NOTHING
	`, subscriberID, chainID, contractAddr, eventName, txHash, blockNumber, logIndex, payload, StatusPending)
	if err != nil {
		return fmt.Errorf("enqueue delivery: %w", err)
	}
	return nil
}

// PendingDelivery is a row to be sent.
type PendingDelivery struct {
	ID           int64
	SubscriberID int64
	WebhookURL   string
	ChainID      int64
	ContractAddr string
	EventName    string
	TxHash       string
	BlockNumber  int64
	LogIndex     int64
	Payload      string
	RetryCount   int
	MaxRetries   int
}

// NextPending returns up to limit pending deliveries with webhook URL, for workers.
func NextPending(ctx context.Context, db *sql.DB, limit int) ([]PendingDelivery, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT d.id, d.subscriber_id, s.webhook_url, d.chain_id, d.contract_address, d.event_name, d.tx_hash, d.block_number, d.log_index, d.payload, d.retry_count
		FROM alert_deliveries d
		JOIN subscribers s ON s.id = d.subscriber_id
		WHERE d.status = ? AND s.webhook_url IS NOT NULL AND s.webhook_url != ''
		ORDER BY d.id
		LIMIT ?
	`, StatusPending, limit)
	if err != nil {
		return nil, fmt.Errorf("query pending: %w", err)
	}
	defer rows.Close()
	var out []PendingDelivery
	for rows.Next() {
		var p PendingDelivery
		if err := rows.Scan(&p.ID, &p.SubscriberID, &p.WebhookURL, &p.ChainID, &p.ContractAddr, &p.EventName, &p.TxHash, &p.BlockNumber, &p.LogIndex, &p.Payload, &p.RetryCount); err != nil {
			return nil, fmt.Errorf("scan pending: %w", err)
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func MarkDelivered(ctx context.Context, db *sql.DB, id int64) error {
	_, err := db.ExecContext(ctx, `UPDATE alert_deliveries SET status = ?, delivered_at = datetime('now') WHERE id = ?`, StatusDelivered, id)
	if err != nil {
		return fmt.Errorf("mark delivered: %w", err)
	}
	return nil
}

func MarkFailed(ctx context.Context, db *sql.DB, id int64, lastError string, incRetry bool) error {
	if incRetry {
		_, err := db.ExecContext(ctx, `UPDATE alert_deliveries SET last_error = ?, retry_count = retry_count + 1, status = ? WHERE id = ?`, lastError, StatusPending, id)
		if err != nil {
			return fmt.Errorf("mark failed retry: %w", err)
		}
		return nil
	}
	_, err := db.ExecContext(ctx, `UPDATE alert_deliveries SET status = ?, last_error = ?, retry_count = retry_count + 1 WHERE id = ?`, StatusFailed, lastError, id)
	if err != nil {
		return fmt.Errorf("mark failed: %w", err)
	}
	return nil
}

// LeasePending marks rows as being processed (optional). We keep status=pending and use retry_count; workers just poll.

// NextRetryAt could be added: backoff by retry_count. For MVP we retry on next poll.
func ShouldRetry(retryCount, maxRetries int) bool {
	return retryCount < maxRetries
}
