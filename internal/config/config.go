package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port               string
	DatabaseURL        string
	RPCURL             string
	StartBlock         int64
	ConfirmationDepth  int64
	WorkerPollInterval time.Duration
	RPCTimeout         time.Duration
}

func Load() (Config, error) {
	c := Config{
		Port:               env("PORT", "3000"),
		DatabaseURL:        env("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/indexer?sslmode=disable"),
		RPCURL:             os.Getenv("RPC_URL"),
		WorkerPollInterval: mustDuration("WORKER_POLL_INTERVAL_MS", 5000),
		RPCTimeout:         mustDuration("RPC_TIMEOUT_MS", 10000),
	}
	var err error
	c.StartBlock, err = parseInt("START_BLOCK", 0)
	if err != nil {
		return c, err
	}
	c.ConfirmationDepth, err = parseInt("CONFIRMATION_DEPTH", 6)
	if err != nil {
		return c, err
	}
	if c.RPCURL == "" {
		return c, fmt.Errorf("RPC_URL is required")
	}
	return c, nil
}

func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
func parseInt(k string, d int64) (int64, error) {
	if os.Getenv(k) == "" {
		return d, nil
	}
	return strconv.ParseInt(os.Getenv(k), 10, 64)
}
func mustDuration(k string, d int64) time.Duration {
	v, _ := parseInt(k, d)
	return time.Duration(v) * time.Millisecond
}
