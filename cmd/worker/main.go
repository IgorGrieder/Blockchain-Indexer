package main

import (
	"blockchain-indexer/internal/config"
	"blockchain-indexer/internal/eth"
	"blockchain-indexer/internal/indexer"
	"blockchain-indexer/internal/storage"
	"context"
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
	w := indexer.Worker{RPC: rpc, Store: db, StartBlock: cfg.StartBlock, ConfirmationDepth: cfg.ConfirmationDepth, PollInterval: cfg.WorkerPollInterval}
	panic(w.Run(context.Background()))
}
