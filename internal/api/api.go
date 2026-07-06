package api

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"blockchain-indexer/internal/indexer"
	"blockchain-indexer/internal/storage"
)

type Server struct {
	Store           *storage.DB
	LatestSafeBlock func() int64
}

func New(s *storage.DB, latest func() int64) http.Handler {
	srv := Server{Store: s, LatestSafeBlock: latest}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", srv.health)
	mux.HandleFunc("GET /indexer/status", srv.status)
	mux.HandleFunc("GET /blocks/latest", srv.latest)
	mux.HandleFunc("GET /blocks/", srv.blocks)
	mux.HandleFunc("GET /transactions/", srv.tx)
	mux.HandleFunc("GET /addresses/", srv.address)
	return mux
}
func write(w http.ResponseWriter, code int, v any) {
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
func errJSON(w http.ResponseWriter, code int, c, m string) {
	write(w, code, map[string]any{"error": map[string]string{"code": c, "message": m}})
}
func (s Server) health(w http.ResponseWriter, r *http.Request) {
	write(w, 200, map[string]string{"status": "ok"})
}
func (s Server) status(w http.ResponseWriter, r *http.Request) {
	n, _ := s.Store.LastIndexedBlock(r.Context(), 0)
	safe := s.LatestSafeBlock()
	write(w, 200, map[string]any{"lastIndexedBlock": n, "latestSafeBlock": safe, "isCaughtUp": n >= safe})
}
func (s Server) latest(w http.ResponseWriter, r *http.Request) {
	b, err := s.Store.LatestBlock(r.Context())
	if err != nil {
		errJSON(w, 404, "BLOCK_NOT_FOUND", "Block not found")
		return
	}
	write(w, 200, b)
}
func (s Server) blocks(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/blocks/")
	parts := strings.Split(strings.Trim(rest, "/"), "/")
	n, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || n < 0 {
		errJSON(w, 400, "INVALID_BLOCK_NUMBER", "Invalid block number")
		return
	}
	if len(parts) == 2 && parts[1] == "transactions" {
		limit := parseLimit(r, 50)
		txs, err := s.Store.TransactionsByBlock(r.Context(), n, limit)
		if err != nil {
			errJSON(w, 500, "DATABASE_ERROR", "Database error")
			return
		}
		write(w, 200, map[string]any{"items": txs, "nextCursor": ""})
		return
	}
	b, err := s.Store.BlockByNumber(r.Context(), n)
	if err == sql.ErrNoRows {
		errJSON(w, 404, "BLOCK_NOT_FOUND", "Block not found")
		return
	}
	if err != nil {
		errJSON(w, 500, "DATABASE_ERROR", "Database error")
		return
	}
	write(w, 200, b)
}
func (s Server) tx(w http.ResponseWriter, r *http.Request) {
	h := strings.TrimPrefix(r.URL.Path, "/transactions/")
	tx, err := s.Store.TransactionByHash(r.Context(), h)
	if err != nil {
		errJSON(w, 404, "TRANSACTION_NOT_FOUND", "Transaction not found")
		return
	}
	write(w, 200, tx)
}
func (s Server) address(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/addresses/")
	addr := strings.TrimSuffix(strings.TrimSuffix(path, "/transactions"), "/")
	a, err := indexer.NormalizeAddress(addr)
	if err != nil {
		errJSON(w, 400, "INVALID_ADDRESS", "Invalid address")
		return
	}
	txs, err := s.Store.AddressTransactions(r.Context(), a, parseLimit(r, 50))
	if err != nil {
		errJSON(w, 500, "DATABASE_ERROR", "Database error")
		return
	}
	write(w, 200, map[string]any{"items": txs, "nextCursor": ""})
}
func parseLimit(r *http.Request, d int64) int64 {
	v, err := strconv.ParseInt(r.URL.Query().Get("limit"), 10, 64)
	if err != nil || v <= 0 || v > 200 {
		return d
	}
	return v
}
