package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server   Server   `yaml:"server"`
	Database Database `yaml:"database"`
	Chains   []Chain  `yaml:"chains"`
	Indexer  Indexer  `yaml:"indexer"`
	Log      Log      `yaml:"log"`
}

type Server struct {
	HTTPAddr        string        `yaml:"http_addr"`
	ShutdownTimeout time.Duration `yaml:"shutdown_timeout"`
}

type Database struct {
	Driver string `yaml:"driver"`
	DSN    string `yaml:"dsn"`
}

type Chain struct {
	ChainID    int64  `yaml:"chain_id"`
	Name       string `yaml:"name"`
	RPCURL     string `yaml:"rpc_url"`
	StartBlock uint64 `yaml:"start_block"`
}

type Indexer struct {
	PollInterval      time.Duration `yaml:"poll_interval"`
	BatchSize         uint64        `yaml:"batch_size"`
	DeliveryWorkers   int           `yaml:"delivery_workers"`
	WebhookTimeout    time.Duration `yaml:"webhook_timeout"`
	WebhookMaxRetries int           `yaml:"webhook_max_retries"`
}

type Log struct {
	Level  string `yaml:"level"`
	Format string `yaml:"format"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	expanded := os.Expand(string(data), envVar)
	var cfg Config
	if err := yaml.Unmarshal([]byte(expanded), &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func envVar(name string) string {
	return os.Getenv(name)
}

func (c *Config) validate() error {
	if c.Server.HTTPAddr == "" {
		c.Server.HTTPAddr = ":8085"
	}
	if c.Server.ShutdownTimeout == 0 {
		c.Server.ShutdownTimeout = 30 * time.Second
	}
	if c.Database.Driver == "" {
		c.Database.Driver = "sqlite3"
	}
	if c.Database.DSN == "" {
		c.Database.DSN = "./data/monitor.db"
	}
	if len(c.Chains) == 0 {
		return fmt.Errorf("at least one chain required")
	}
	for i := range c.Chains {
		if c.Chains[i].RPCURL == "" {
			return fmt.Errorf("chain %d: rpc_url required", c.Chains[i].ChainID)
		}
	}
	if c.Indexer.PollInterval == 0 {
		c.Indexer.PollInterval = 12 * time.Second
	}
	if c.Indexer.BatchSize == 0 {
		c.Indexer.BatchSize = 2000
	}
	if c.Indexer.DeliveryWorkers <= 0 {
		c.Indexer.DeliveryWorkers = 4
	}
	if c.Indexer.WebhookTimeout == 0 {
		c.Indexer.WebhookTimeout = 15 * time.Second
	}
	if c.Indexer.WebhookMaxRetries <= 0 {
		c.Indexer.WebhookMaxRetries = 3
	}
	return nil
}

// DSNWithEnv expands DSN using env (e.g. password). Optional.
func DSNWithEnv(dsn string) string {
	return os.Expand(dsn, func(key string) string {
		if v, err := strconv.Unquote(os.Getenv(key)); err == nil {
			return v
		}
		return os.Getenv(key)
	})
}
