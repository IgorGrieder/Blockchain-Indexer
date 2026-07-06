package main

import (
	"context"
	"log/slog"
	"net/http"

	"blockchain-indexer/internal/api"
	"blockchain-indexer/internal/config"
	"blockchain-indexer/internal/eth"
	"blockchain-indexer/internal/storage"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}
	db, err := storage.Open(cfg.DatabaseURL)
	if err != nil {
		panic(err)
	}
	rpc := eth.NewClient(cfg.RPCURL, cfg.RPCTimeout)
	latest := func() int64 { n, _ := rpc.LatestBlockNumber(context.Background()); return n - cfg.ConfirmationDepth }
	slog.Info("api listening", "port", cfg.Port)
	panic(http.ListenAndServe(":"+cfg.Port, api.New(db, latest)))
}
