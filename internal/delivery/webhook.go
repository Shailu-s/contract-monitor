package delivery

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/contract-monitor/monitor/internal/store"
)

// Worker processes pending alert_deliveries and POSTs payload to webhook. Retries on failure up to maxRetries.
type Worker struct {
	db            *sql.DB
	client        *http.Client
	pollInterval  time.Duration
	batchSize     int
	maxRetries    int
}

func NewWorker(db *sql.DB, timeout time.Duration, pollInterval time.Duration, batchSize, maxRetries int) *Worker {
	if batchSize <= 0 {
		batchSize = 10
	}
	return &Worker{
		db:           db,
		client:       &http.Client{Timeout: timeout},
		pollInterval: pollInterval,
		batchSize:    batchSize,
		maxRetries:   maxRetries,
	}
}

func (w *Worker) Run(ctx context.Context) error {
	ticker := time.NewTicker(w.pollInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if err := w.processBatch(ctx); err != nil {
				slog.Error("delivery batch", "err", err)
			}
		}
	}
}

func (w *Worker) processBatch(ctx context.Context) error {
	pending, err := store.NextPending(ctx, w.db, w.batchSize)
	if err != nil {
		return err
	}
	for _, p := range pending {
		p.MaxRetries = w.maxRetries
		if err := w.sendOne(ctx, p); err != nil {
			slog.Warn("send delivery", "id", p.ID, "err", err)
		}
	}
	return nil
}

func (w *Worker) sendOne(ctx context.Context, p store.PendingDelivery) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.WebhookURL, bytes.NewReader([]byte(p.Payload)))
	if err != nil {
		return fmt.Errorf("new request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := w.client.Do(req)
	if err != nil {
		incRetry := store.ShouldRetry(p.RetryCount, p.MaxRetries)
		_ = store.MarkFailed(ctx, w.db, p.ID, err.Error(), incRetry)
		return err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		incRetry := store.ShouldRetry(p.RetryCount, p.MaxRetries)
		_ = store.MarkFailed(ctx, w.db, p.ID, fmt.Sprintf("HTTP %d: %s", resp.StatusCode, string(body)), incRetry)
		return fmt.Errorf("webhook HTTP %d: %s", resp.StatusCode, string(body))
	}
	return store.MarkDelivered(ctx, w.db, p.ID)
}

// PayloadForSubscriber builds the JSON body sent to webhooks (chainId, contract, event_name, tx_hash, block, log_index).
func PayloadForSubscriber(chainID int64, contract, eventName, txHash string, blockNum, logIndex uint64) ([]byte, error) {
	return json.Marshal(map[string]interface{}{
		"chain_id":     chainID,
		"contract":     contract,
		"event_name":   eventName,
		"tx_hash":      txHash,
		"block_number": blockNum,
		"log_index":    logIndex,
	})
}
