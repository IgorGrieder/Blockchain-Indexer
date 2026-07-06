package storage

import (
	"context"
	"database/sql"
	"time"

	"blockchain-indexer/internal/eth"
	_ "github.com/jackc/pgx/v5/stdlib"
)

type DB struct{ *sql.DB }

func Open(url string) (*DB, error) {
	db, err := sql.Open("pgx", url)
	if err != nil {
		return nil, err
	}
	return &DB{db}, db.Ping()
}

type BlockRow struct {
	Number           int64     `json:"number"`
	Hash             string    `json:"hash"`
	ParentHash       string    `json:"parentHash"`
	Timestamp        time.Time `json:"timestamp"`
	Miner            string    `json:"miner"`
	GasUsed          string    `json:"gasUsed"`
	GasLimit         string    `json:"gasLimit"`
	TransactionCount int       `json:"transactionCount"`
}
type StoredBlock struct {
	Number     int64
	Hash       string
	ParentHash string
}
type TxRow struct {
	Hash             string `json:"hash"`
	BlockNumber      int64  `json:"blockNumber"`
	BlockHash        string `json:"blockHash"`
	TransactionIndex int64  `json:"transactionIndex"`
	FromAddress      string `json:"fromAddress"`
	ToAddress        string `json:"toAddress"`
	ValueWei         string `json:"valueWei"`
	Gas              string `json:"gas"`
	GasPrice         string `json:"gasPrice"`
	Nonce            string `json:"nonce"`
	Input            string `json:"input"`
}

func (db *DB) LastIndexedBlock(ctx context.Context, start int64) (int64, error) {
	var n sql.NullInt64
	err := db.QueryRowContext(ctx, "select last_indexed_block from indexer_state where name='main'").Scan(&n)
	if err == sql.ErrNoRows {
		return start - 1, nil
	}
	if err != nil {
		return 0, err
	}
	return n.Int64, nil
}
func (db *DB) LatestBlock(ctx context.Context) (BlockRow, error) {
	return db.blockQuery(ctx, "select number,hash,parent_hash,timestamp,miner,gas_used,gas_limit,transaction_count from blocks order by number desc limit 1")
}
func (db *DB) BlockByNumber(ctx context.Context, n int64) (BlockRow, error) {
	return db.blockQuery(ctx, "select number,hash,parent_hash,timestamp,miner,gas_used,gas_limit,transaction_count from blocks where number=$1", n)
}
func (db *DB) blockQuery(ctx context.Context, q string, args ...any) (BlockRow, error) {
	var b BlockRow
	err := db.QueryRowContext(ctx, q, args...).Scan(&b.Number, &b.Hash, &b.ParentHash, &b.Timestamp, &b.Miner, &b.GasUsed, &b.GasLimit, &b.TransactionCount)
	return b, err
}
func (db *DB) PreviousBlock(ctx context.Context, n int64) (StoredBlock, error) {
	var b StoredBlock
	err := db.QueryRowContext(ctx, "select number,hash,parent_hash from blocks where number=$1", n).Scan(&b.Number, &b.Hash, &b.ParentHash)
	return b, err
}

func (db *DB) RollbackFrom(ctx context.Context, n int64) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, "delete from transactions where block_number >= $1", n); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "delete from blocks where number >= $1", n); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "insert into indexer_state(name,last_indexed_block,updated_at) values('main',$1,now()) on conflict(name) do update set last_indexed_block=$1, updated_at=now()", n-1)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (db *DB) InsertBlock(ctx context.Context, b eth.Block) error {
	number, _ := eth.HexToInt64(b.Number)
	tsInt, _ := eth.HexToInt64(b.Timestamp)
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, `insert into blocks(number,hash,parent_hash,timestamp,miner,gas_used,gas_limit,transaction_count) values($1,$2,$3,$4,$5,$6,$7,$8) on conflict(number) do nothing`, number, b.Hash, b.ParentHash, time.Unix(tsInt, 0).UTC(), b.Miner, b.GasUsed, b.GasLimit, len(b.Transactions))
	if err != nil {
		return err
	}
	for _, t := range b.Transactions {
		idx, _ := eth.HexToInt64(t.TransactionIndex)
		_, err = tx.ExecContext(ctx, `insert into transactions(hash,block_number,block_hash,transaction_index,from_address,to_address,value_wei,gas,gas_price,nonce,input) values($1,$2,$3,$4,lower($5),lower($6),$7,$8,$9,$10,$11) on conflict(hash) do nothing`, t.Hash, number, b.Hash, idx, t.From, t.To, t.Value, t.Gas, t.GasPrice, t.Nonce, t.Input)
		if err != nil {
			return err
		}
	}
	_, err = tx.ExecContext(ctx, `insert into indexer_state(name,last_indexed_block,updated_at) values('main',$1,now()) on conflict(name) do update set last_indexed_block=$1, updated_at=now()`, number)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (db *DB) TransactionsByBlock(ctx context.Context, n, limit int64) ([]TxRow, error) {
	return db.txRows(ctx, "select hash,block_number,block_hash,transaction_index,from_address,to_address,value_wei,gas,gas_price,nonce,input from transactions where block_number=$1 order by transaction_index asc limit $2", n, limit)
}
func (db *DB) TransactionByHash(ctx context.Context, h string) (TxRow, error) {
	rows, err := db.txRows(ctx, "select hash,block_number,block_hash,transaction_index,from_address,to_address,value_wei,gas,gas_price,nonce,input from transactions where hash=$1", h)
	if err != nil || len(rows) == 0 {
		return TxRow{}, sql.ErrNoRows
	}
	return rows[0], nil
}
func (db *DB) AddressTransactions(ctx context.Context, a string, limit int64) ([]TxRow, error) {
	return db.txRows(ctx, "select hash,block_number,block_hash,transaction_index,from_address,to_address,value_wei,gas,gas_price,nonce,input from transactions where from_address=$1 or to_address=$1 order by block_number desc, transaction_index desc limit $2", a, limit)
}
func (db *DB) txRows(ctx context.Context, q string, args ...any) ([]TxRow, error) {
	rows, err := db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []TxRow{}
	for rows.Next() {
		var t TxRow
		if err := rows.Scan(&t.Hash, &t.BlockNumber, &t.BlockHash, &t.TransactionIndex, &t.FromAddress, &t.ToAddress, &t.ValueWei, &t.Gas, &t.GasPrice, &t.Nonce, &t.Input); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}
