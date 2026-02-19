package store

import (
	"context"
	"database/sql"
	"fmt"
)

func GetCheckpoint(ctx context.Context, db *sql.DB, chainID int64) (uint64, error) {
	var blockNumber uint64
	err := db.QueryRowContext(ctx, `SELECT block_number FROM indexed_blocks WHERE chain_id = ?`, chainID).Scan(&blockNumber)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("get checkpoint: %w", err)
	}
	return blockNumber, nil
}

func SetCheckpoint(ctx context.Context, db *sql.DB, chainID int64, blockNumber uint64) error {
	_, err := db.ExecContext(ctx, `
		INSERT INTO indexed_blocks (chain_id, block_number, updated_at) VALUES (?, ?, datetime('now'))
		ON CONFLICT(chain_id) DO UPDATE SET block_number = ?, updated_at = datetime('now')
	`, chainID, blockNumber, blockNumber)
	if err != nil {
		return fmt.Errorf("set checkpoint: %w", err)
	}
	return nil
}
