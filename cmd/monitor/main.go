package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/contract-monitor/monitor/internal/config"
	"github.com/contract-monitor/monitor/internal/delivery"
	"github.com/contract-monitor/monitor/internal/indexer"
	"github.com/contract-monitor/monitor/internal/store"
)

func main() {
	cfgPath := os.Getenv("CONFIG")
	if cfgPath == "" {
		cfgPath = "configs/config.yaml"
	}
	cfg, err := config.Load(cfgPath)
	if err != nil {
		slog.Error("load config", "err", err)
		os.Exit(1)
	}
	setupLog(cfg.Log)

	db, err := store.Open(cfg.Database.Driver, cfg.Database.DSN)
	if err != nil {
		slog.Error("open db", "err", err)
		os.Exit(1)
	}
	defer db.Close()
	if err := store.Migrate(context.Background(), db); err != nil {
		slog.Error("migrate", "err", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Start one indexer per chain
	for _, ch := range cfg.Chains {
		idx, err := indexer.New(indexer.Config{
			ChainID:    ch.ChainID,
			ChainName:  ch.Name,
			RPCURL:     ch.RPCURL,
			StartBlock: ch.StartBlock,
			DB:         db,
		})
		if err != nil {
			slog.Error("create indexer", "chain", ch.Name, "err", err)
			os.Exit(1)
		}
		ch := ch
		go func() {
			if err := idx.Run(ctx, cfg.Indexer.PollInterval, cfg.Indexer.BatchSize); err != nil && ctx.Err() == nil {
				slog.Error("indexer exited", "chain", ch.Name, "err", err)
			}
		}()
	}

	// Delivery workers
	for i := 0; i < cfg.Indexer.DeliveryWorkers; i++ {
		w := delivery.NewWorker(db, cfg.Indexer.WebhookTimeout, 5*time.Second, 20, cfg.Indexer.WebhookMaxRetries)
		go func() {
			if err := w.Run(ctx); err != nil && ctx.Err() == nil {
				slog.Error("delivery worker exited", "err", err)
			}
		}()
	}

	// HTTP API: health, subscribe, watch
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", health)
	mux.HandleFunc("POST /subscribers", handleAddSubscriber(db))
	mux.HandleFunc("POST /watches", handleAddWatch(db))
	srv := &http.Server{Addr: cfg.Server.HTTPAddr, Handler: mux}
	go func() {
		slog.Info("http listening", "addr", cfg.Server.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("http serve", "err", err)
		}
	}()

	<-ctx.Done()
	slog.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}

func setupLog(c config.Log) {
	var level slog.Level
	_ = level.UnmarshalText([]byte(c.Level))
	opts := &slog.HandlerOptions{Level: level}
	var h slog.Handler
	if c.Format == "json" {
		h = slog.NewJSONHandler(os.Stdout, opts)
	} else {
		h = slog.NewTextHandler(os.Stdout, opts)
	}
	slog.SetDefault(slog.New(h))
}

func health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func handleAddSubscriber(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var body struct {
			WebhookURL   string `json:"webhook_url"`
			EventFilter  string `json:"event_filter"`
			Meta         string `json:"meta"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		if body.WebhookURL == "" {
			http.Error(w, "webhook_url required", http.StatusBadRequest)
			return
		}
		id, err := store.AddSubscriber(r.Context(), db, body.WebhookURL, body.EventFilter, body.Meta)
		if err != nil {
			slog.Error("add subscriber", "err", err)
			http.Error(w, "failed to add subscriber", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]int64{"id": id})
	}
}

func handleAddWatch(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var body struct {
			SubscriberID   int64  `json:"subscriber_id"`
			ChainID        int64  `json:"chain_id"`
			ContractAddress string `json:"contract_address"`
			EventFilter    string `json:"event_filter"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		if body.SubscriberID == 0 || body.ChainID == 0 || body.ContractAddress == "" {
			http.Error(w, "subscriber_id, chain_id, contract_address required", http.StatusBadRequest)
			return
		}
		if err := store.AddWatchedContract(r.Context(), db, body.SubscriberID, body.ChainID, body.ContractAddress, body.EventFilter); err != nil {
			slog.Error("add watch", "err", err)
			http.Error(w, "failed to add watch", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusCreated)
	}
}
