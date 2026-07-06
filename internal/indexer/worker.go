package indexer

import (
	"context"
	"log/slog"
	"time"

	"blockchain-indexer/internal/eth"
	"blockchain-indexer/internal/storage"
)

type Worker struct {
	RPC interface {
		LatestBlockNumber(context.Context) (int64, error)
		BlockByNumber(context.Context, int64) (eth.Block, error)
	}
	Store             *storage.DB
	StartBlock        int64
	ConfirmationDepth int64
	PollInterval      time.Duration
}

func (w Worker) Run(ctx context.Context) error {
	ticker := time.NewTicker(w.PollInterval)
	defer ticker.Stop()
	for {
		if err := w.Once(ctx); err != nil {
			slog.Error("indexer iteration failed", "error", err)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

func (w Worker) Once(ctx context.Context) error {
	slog.Info("worker started")
	latest, err := w.RPC.LatestBlockNumber(ctx)
	if err != nil {
		slog.Error("RPC error", "error", err)
		return err
	}
	safe := latest - w.ConfirmationDepth
	slog.Info("latest block fetched", "latest", latest, "safe", safe)
	last, err := w.Store.LastIndexedBlock(ctx, w.StartBlock)
	if err != nil {
		return err
	}
	for n := last + 1; n <= safe; n++ {
		b, err := w.RPC.BlockByNumber(ctx, n)
		if err != nil {
			return err
		}
		if n > w.StartBlock {
			prev, err := w.Store.PreviousBlock(ctx, n-1)
			if err == nil && prev.Hash != "" && prev.Hash != b.ParentHash {
				slog.Warn("reorg detected", "from", n-1)
				if err := w.Store.RollbackFrom(ctx, n-1); err != nil {
					return err
				}
				return nil
			}
		}
		if err := w.Store.InsertBlock(ctx, b); err != nil {
			return err
		}
		slog.Info("block indexed", "number", n, "hash", b.Hash)
	}
	return nil
}
