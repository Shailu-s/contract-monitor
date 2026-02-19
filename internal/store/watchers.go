package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

// Watcher is a (subscriber_id, chain_id, contract_address) with optional event_filter.
type Watcher struct {
	SubscriberID   int64
	ChainID        int64
	ContractAddr   string
	EventFilter    string // comma-separated event names, empty = all
	WebhookURL     string
}

// AddSubscriber inserts a subscriber and returns id.
func AddSubscriber(ctx context.Context, db *sql.DB, webhookURL, eventFilter, meta string) (int64, error) {
	r, err := db.ExecContext(ctx,
		`INSERT INTO subscribers (webhook_url, event_filter, meta) VALUES (?, ?, ?)`,
		webhookURL, eventFilter, meta)
	if err != nil {
		return 0, fmt.Errorf("insert subscriber: %w", err)
	}
	id, err := r.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("last insert id: %w", err)
	}
	return id, nil
}

// AddWatchedContract adds a (subscriber_id, chain_id, contract_address). eventFilter optional.
func AddWatchedContract(ctx context.Context, db *sql.DB, subscriberID, chainID int64, contractAddress, eventFilter string) error {
	_, err := db.ExecContext(ctx,
		`INSERT INTO watched_contracts (subscriber_id, chain_id, contract_address, event_filter) VALUES (?, ?, ?, ?)`,
		subscriberID, chainID, strings.TrimPrefix(strings.ToLower(contractAddress), "0x"), eventFilter)
	if err != nil {
		return fmt.Errorf("insert watched_contract: %w", err)
	}
	return nil
}

// WatchersForContract returns all watchers (subscriber + webhook) for the given chain and contract.
func WatchersForContract(ctx context.Context, db *sql.DB, chainID int64, contractAddr string) ([]Watcher, error) {
	addr := strings.TrimPrefix(strings.ToLower(contractAddr), "0x")
	rows, err := db.QueryContext(ctx, `
		SELECT w.subscriber_id, w.chain_id, w.contract_address, COALESCE(w.event_filter, s.event_filter, ''), COALESCE(s.webhook_url, '')
		FROM watched_contracts w
		JOIN subscribers s ON s.id = w.subscriber_id
		WHERE w.chain_id = ? AND w.contract_address = ?
	`, chainID, addr)
	if err != nil {
		return nil, fmt.Errorf("query watchers: %w", err)
	}
	defer rows.Close()
	var out []Watcher
	for rows.Next() {
		var w Watcher
		var contractAddress string
		if err := rows.Scan(&w.SubscriberID, &w.ChainID, &contractAddress, &w.EventFilter, &w.WebhookURL); err != nil {
			return nil, fmt.Errorf("scan watcher: %w", err)
		}
		w.ContractAddr = contractAddress
		out = append(out, w)
	}
	return out, rows.Err()
}

// AllWatchersByChainContract returns map[chainID]map[contractAddr][]Watcher for indexing.
func AllWatchersByChainContract(ctx context.Context, db *sql.DB) (map[int64]map[string][]Watcher, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT w.subscriber_id, w.chain_id, w.contract_address, COALESCE(w.event_filter, s.event_filter, ''), COALESCE(s.webhook_url, '')
		FROM watched_contracts w
		JOIN subscribers s ON s.id = w.subscriber_id
		WHERE s.webhook_url IS NOT NULL AND s.webhook_url != ''
	`)
	if err != nil {
		return nil, fmt.Errorf("query all watchers: %w", err)
	}
	defer rows.Close()
	out := make(map[int64]map[string][]Watcher)
	for rows.Next() {
		var w Watcher
		var contractAddress string
		if err := rows.Scan(&w.SubscriberID, &w.ChainID, &contractAddress, &w.EventFilter, &w.WebhookURL); err != nil {
			return nil, fmt.Errorf("scan watcher: %w", err)
		}
		w.ContractAddr = contractAddress
		if out[w.ChainID] == nil {
			out[w.ChainID] = make(map[string][]Watcher)
		}
		out[w.ChainID][contractAddress] = append(out[w.ChainID][contractAddress], w)
	}
	return out, rows.Err()
}

// WatchedContractAddresses returns the set of contract addresses (lowercase, no 0x) watched on the given chain.
func WatchedContractAddresses(ctx context.Context, db *sql.DB, chainID int64) (map[string]struct{}, error) {
	rows, err := db.QueryContext(ctx, `SELECT DISTINCT contract_address FROM watched_contracts WHERE chain_id = ?`, chainID)
	if err != nil {
		return nil, fmt.Errorf("query watched: %w", err)
	}
	defer rows.Close()
	out := make(map[string]struct{})
	for rows.Next() {
		var addr string
		if err := rows.Scan(&addr); err != nil {
			return nil, fmt.Errorf("scan: %w", err)
		}
		out[addr] = struct{}{}
	}
	return out, rows.Err()
}

// EventAllowed returns true if eventName is allowed by filter (empty = all, else comma-separated list).
func EventAllowed(eventName, filter string) bool {
	filter = strings.TrimSpace(filter)
	if filter == "" {
		return true
	}
	for _, f := range strings.Split(filter, ",") {
		if strings.TrimSpace(f) == eventName {
			return true
		}
	}
	return false
}
