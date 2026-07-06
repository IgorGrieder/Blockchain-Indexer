# Blockchain Indexer Backend in Go

This project is a Go implementation of the blockchain indexer interview goal. It indexes Ethereum-compatible blocks and transactions from a JSON-RPC endpoint, stores them in PostgreSQL, and exposes REST APIs for querying indexed chain data.

The original Markdown spec mentioned TypeScript and Fastify. This repository keeps the same backend ideas but implements them in Go using the standard HTTP server, `database/sql`, the `pgx` PostgreSQL driver, plain SQL migrations, Docker Compose, and Go tests.

## What This Project Demonstrates

- EVM JSON-RPC integration.
- Background worker design.
- Idempotent block and transaction persistence.
- Restart-safe indexing progress.
- Basic blockchain reorg detection.
- PostgreSQL schema design for chain data.
- Cursor utility and route validation helpers.
- REST APIs for blocks, transactions, indexer status, and address activity.
- Interview-ready trade-offs around scaling, failures, and blockchain infrastructure.

## Architecture

```mermaid
flowchart TD
    RPC[Ethereum JSON-RPC Node] --> Worker[Indexer Worker]
    Worker --> DB[(PostgreSQL)]
    API[Go REST API] --> DB
    Client[Client / Explorer] --> API
```

The system has two binaries:

- `cmd/worker`: continuously fetches and stores blocks.
- `cmd/server`: exposes query APIs over HTTP.

Both binaries share the same PostgreSQL database.

## Directory Structure

```txt
cmd/
  server/          HTTP API entrypoint
  worker/          background indexer entrypoint
internal/
  api/             REST routes and JSON error responses
  config/          environment configuration
  cursor/          cursor encode/decode helper
  eth/             Ethereum JSON-RPC client, hex helpers, RPC types
  indexer/         worker loop, reorg logic, address normalization
  storage/         PostgreSQL queries and transactions
migrations/        database schema
Dockerfile
docker-compose.yml
```

## Configuration

Environment variables:

| Variable | Default | Meaning |
| --- | --- | --- |
| `PORT` | `3000` | HTTP API port |
| `DATABASE_URL` | `postgres://postgres:postgres@localhost:5432/indexer?sslmode=disable` | PostgreSQL connection string |
| `RPC_URL` | required | Ethereum-compatible JSON-RPC endpoint |
| `START_BLOCK` | `0` | First block to index if no progress exists |
| `CONFIRMATION_DEPTH` | `6` | Blocks to wait before considering a block safe |
| `WORKER_POLL_INTERVAL_MS` | `5000` | Worker loop delay |
| `RPC_TIMEOUT_MS` | `10000` | JSON-RPC HTTP timeout |

## Run Locally

Run tests:

```bash
go test ./...
```

Start with Docker Compose:

```bash
RPC_URL=https://your-rpc.example docker compose up --build
```

Run manually:

```bash
export RPC_URL=https://your-rpc.example
go run ./cmd/server
go run ./cmd/worker
```

The Compose setup starts PostgreSQL, the API, and the worker. The migration file is mounted into PostgreSQL's init directory.

## Worker Flow

The worker follows this loop:

```txt
latestBlock = eth_blockNumber()
safeHead = latestBlock - CONFIRMATION_DEPTH
lastIndexedBlock = read indexer_state

for blockNumber from lastIndexedBlock + 1 to safeHead:
    block = eth_getBlockByNumber(blockNumber, true)
    check previous hash against block.parentHash
    insert block
    insert transactions
    update indexer_state
```

The important detail is that block insert, transaction inserts, and progress update happen inside one database transaction. That means a crash cannot leave progress ahead of the data.

## Why Index Instead Of Querying RPC Directly

RPC nodes are optimized for chain access, not application queries. If an app needs queries like "all transactions for this address" or "latest indexed block," raw RPC is slow and awkward.

Indexing gives:

- Fast PostgreSQL indexes.
- Stable API responses.
- Query patterns designed for the application.
- Better control over retries, failures, and provider rate limits.
- Ability to join chain data with application data later.

## Database Schema

### `blocks`

Stores canonical block metadata:

- `number`: unique block number.
- `hash`: unique block hash.
- `parent_hash`: used for reorg detection.
- `timestamp`, `miner`, `gas_used`, `gas_limit`, `transaction_count`.

Indexes:

- `number`
- `hash`

### `transactions`

Stores transactions inside indexed blocks:

- `hash`: unique transaction hash.
- `block_number`, `block_hash`, `transaction_index`.
- `from_address`, `to_address`.
- `value_wei`, `gas`, `gas_price`, `nonce`, `input`.

Indexes support block queries and address activity:

- `block_number`
- `from_address`
- `to_address`
- `(from_address, block_number)`
- `(to_address, block_number)`

### `indexer_state`

Tracks worker progress:

- `name`: current worker state key, currently `main`.
- `last_indexed_block`: last block committed successfully.
- `updated_at`: progress update time.

## Idempotency

The worker is safe to restart because PostgreSQL unique constraints prevent duplicate blocks and transactions.

The project uses:

- `blocks.number unique`
- `blocks.hash unique`
- `transactions.hash unique`
- `insert ... on conflict do nothing`

If the worker fetches the same block again after a restart, the database does not duplicate data. This is one of the most important things to mention in an interview: distributed systems retry, so writes must be safe to repeat.

## Reorg Handling

A blockchain reorg happens when the chain temporarily follows one branch and then switches to another branch. This can make previously seen blocks non-canonical.

The worker stores every block's `hash` and `parent_hash`. Before inserting block `N`, it loads block `N-1` and checks:

```txt
storedPrevious.hash == newBlock.parentHash
```

If the hashes differ, a reorg is detected. The worker deletes indexed transactions and blocks from the conflict point onward, moves `indexer_state` backward, and continues from the corrected chain.

This implementation is intentionally basic. In production, reorg handling would likely walk backward until it finds a common ancestor and might keep orphaned block history for debugging.

## REST API

### Health

```http
GET /health
```

Response:

```json
{"status":"ok"}
```

### Indexer Status

```http
GET /indexer/status
```

Response:

```json
{
  "lastIndexedBlock": 12345,
  "latestSafeBlock": 12355,
  "isCaughtUp": false
}
```

### Latest Indexed Block

```http
GET /blocks/latest
```

### Block By Number

```http
GET /blocks/12345
```

### Transactions By Block

```http
GET /blocks/12345/transactions?limit=50&cursor=...
```

### Transaction By Hash

```http
GET /transactions/0xabc...
```

### Address Activity

```http
GET /addresses/0xabc0000000000000000000000000000000000000/transactions?limit=50&cursor=...
```

## Error Responses

Errors use a stable JSON shape:

```json
{
  "error": {
    "code": "BLOCK_NOT_FOUND",
    "message": "Block not found"
  }
}
```

Examples:

- `INVALID_BLOCK_NUMBER`
- `INVALID_ADDRESS`
- `BLOCK_NOT_FOUND`
- `TRANSACTION_NOT_FOUND`
- `DATABASE_ERROR`

## Tests

Run:

```bash
go test ./...
```

Current tests cover:

- Hex block conversion.
- Cursor round trip.
- Address normalization.
- Reorg detection logic.

The storage layer is written so integration tests could be added later with a real PostgreSQL test container.

## Failure Scenarios

### RPC Timeout

The RPC client uses an HTTP timeout. A worker iteration returns an error and the next polling cycle retries.

### Invalid RPC Response

The JSON-RPC client validates that the response has a non-null result and returns typed Go errors for malformed responses.

### Worker Crash After Block Insert

Block, transactions, and progress are committed in the same transaction. If the transaction does not commit, progress does not advance. If it commits, the block is safely indexed.

### Duplicate Block

Unique constraints and `on conflict do nothing` prevent duplicates.

### Reorg

Parent hash mismatch triggers rollback from the conflict point.

### PostgreSQL Unavailable

API requests return database errors and the worker iteration fails. In production this would be combined with health checks, backoff, and alerting.

## Trade-Offs

| Choice | Benefit | Cost |
| --- | --- | --- |
| Single worker loop | Simple and explainable | Not maximum throughput |
| PostgreSQL | Strong consistency and indexes | Needs partitioning at high scale |
| `on conflict do nothing` | Simple idempotency | Can hide unexpected duplicates unless logged |
| Confirmation depth | Reduces reorg risk | Adds indexing delay |
| Basic reorg rollback | Easy to reason about | Not enough for deep or complex reorg analytics |

## Scaling Ideas

- Batch inserts for transactions.
- Partition `transactions` by block range or time.
- Separate read replicas for API traffic.
- Publish indexed blocks to Kafka for downstream consumers.
- Parallelize historical backfills by block ranges.
- Keep a single canonical head worker for live indexing to avoid ordering problems.
- Add Prometheus metrics for lag, blocks indexed, RPC errors, and DB latency.

## What To Say In The Interview

Use this explanation:

> I built a Go blockchain indexer that converts Ethereum JSON-RPC data into queryable PostgreSQL tables. The worker asks for the latest block, subtracts a confirmation depth, then fetches safe blocks one by one. Each block, its transactions, and the updated progress are committed in one database transaction, so the worker can resume safely after crashes. I used unique constraints and conflict-safe inserts to make the worker idempotent. I also added basic reorg detection by checking that the previously indexed block hash matches the parent hash of the next block.

If they ask why indexers matter:

> Blockchain nodes are not designed for application-specific queries. If I need address activity or pagination, querying raw RPC directly is expensive and unreliable. An indexer turns chain data into database tables with indexes and APIs designed for product use cases.

If they ask about reorgs:

> A reorg means a block that looked canonical is replaced by another branch. I store both hash and parent hash. Before adding a new block, I verify that it points to the block I previously stored. If it does not, I roll back from the conflict point and continue.

If they ask about production improvements:

> I would add batched writes, metrics, retries with exponential backoff, partitioned tables, a deeper reorg walker, Kafka events for downstream systems, and possibly separate backfill workers from live indexing.

## 60-Second Pitch

I built a Go blockchain indexer that reads finalized EVM blocks from JSON-RPC, stores blocks and transactions in PostgreSQL, and exposes explorer-style APIs. The worker is restart-safe because progress is committed in the same transaction as indexed data, and duplicate data is prevented by unique constraints. I also implemented basic reorg detection by validating parent hashes, so the indexer can roll back conflicting blocks and continue on the canonical chain. This mirrors how blockchain infrastructure teams turn slow RPC access into queryable, reliable backend data.
