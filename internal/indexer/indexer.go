package indexer

import (
	"context"
	"database/sql"
	"encoding/json"
	"log/slog"
	"math/big"
	"strings"
	"time"

	"github.com/contract-monitor/monitor/internal/events"
	"github.com/contract-monitor/monitor/internal/store"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

type Indexer struct {
	chainID    int64
	chainName  string
	rpcURL     string
	startBlock uint64
	topics     []common.Hash
	client     *ethclient.Client
	db         *sql.DB
}

type Config struct {
	ChainID    int64
	ChainName  string
	RPCURL     string
	StartBlock uint64
	Topics     []common.Hash
	DB         *sql.DB
}

// New creates an indexer for one chain. Call Run(ctx) in a goroutine.
func New(cfg Config) (*Indexer, error) {
	client, err := ethclient.Dial(cfg.RPCURL)
	if err != nil {
		return nil, err
	}
	topics := cfg.Topics
	if len(topics) == 0 {
		topics = events.MVPTopics()
	}
	return &Indexer{
		chainID:    cfg.ChainID,
		chainName:  cfg.ChainName,
		rpcURL:     cfg.RPCURL,
		startBlock: cfg.StartBlock,
		topics:     topics,
		client:     client,
		db:         cfg.DB,
	}, nil
}

// Run polls from checkpoint, fetches logs for watched contracts only, enqueues deliveries.
func (x *Indexer) Run(ctx context.Context, pollInterval time.Duration, batchSize uint64) error {
	from, err := store.GetCheckpoint(ctx, x.db, x.chainID)
	if err != nil {
		return err
	}
	if from == 0 && x.startBlock > 0 {
		from = x.startBlock
	}

	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			to, err := x.blockNumber(ctx)
			if err != nil {
				slog.Error("block number", "chain", x.chainName, "err", err)
				continue
			}
			if from > to {
				continue
			}
			end := from + batchSize - 1
			if end > to {
				end = to
			}
			if err := x.indexRange(ctx, from, end); err != nil {
				slog.Error("index range", "chain", x.chainName, "from", from, "to", end, "err", err)
				continue
			}
			if err := store.SetCheckpoint(ctx, x.db, x.chainID, end); err != nil {
				slog.Error("set checkpoint", "chain", x.chainName, "err", err)
				continue
			}
			from = end + 1
		}
	}
}

func (x *Indexer) blockNumber(ctx context.Context) (uint64, error) {
	return x.client.BlockNumber(ctx)
}

func (x *Indexer) indexRange(ctx context.Context, from, to uint64) error {
	watchedAddrs, err := store.WatchedContractAddresses(ctx, x.db, x.chainID)
	if err != nil {
		return err
	}
	if len(watchedAddrs) == 0 {
		return nil
	}

	addrFilter := make([]common.Address, 0, len(watchedAddrs))
	for a := range watchedAddrs {
		addrFilter = append(addrFilter, common.HexToAddress("0x"+a))
	}

	logs, err := x.client.FilterLogs(ctx, ethereum.FilterQuery{
		FromBlock: new(big.Int).SetUint64(from),
		ToBlock:   new(big.Int).SetUint64(to),
		Addresses: addrFilter,
		Topics:    [][]common.Hash{x.topics},
	})
	if err != nil {
		return err
	}

	for _, l := range logs {
		if len(l.Topics) == 0 {
			continue
		}
		topic0 := l.Topics[0]
		eventName, ok := events.TopicToName[topic0]
		if !ok {
			continue
		}
		contractAddr := strings.TrimPrefix(strings.ToLower(l.Address.Hex()), "0x")
		watchers, err := store.WatchersForContract(ctx, x.db, x.chainID, contractAddr)
		if err != nil {
			slog.Warn("watchers for contract", "err", err)
			continue
		}
		payload := alertPayload{
			ChainID:     x.chainID,
			Contract:    contractAddr,
			EventName:   eventName,
			TxHash:      l.TxHash.Hex(),
			BlockNumber: l.BlockNumber,
			LogIndex:    uint64(l.Index),
		}
		payloadBytes, _ := json.Marshal(payload)
		for _, w := range watchers {
			if !store.EventAllowed(eventName, w.EventFilter) {
				continue
			}
			if w.WebhookURL == "" {
				continue
			}
			if err := store.EnqueueDelivery(ctx, x.db, w.SubscriberID, x.chainID, contractAddr, eventName, l.TxHash.Hex(), int64(l.BlockNumber), int64(l.Index), string(payloadBytes)); err != nil {
				slog.Warn("enqueue delivery", "err", err)
			}
		}
	}
	return nil
}

type alertPayload struct {
	ChainID     int64  `json:"chain_id"`
	Contract    string `json:"contract"`
	EventName   string `json:"event_name"`
	TxHash      string `json:"tx_hash"`
	BlockNumber uint64 `json:"block_number"`
	LogIndex    uint64 `json:"log_index"`
}
