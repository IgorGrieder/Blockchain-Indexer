create table if not exists blocks (
  id bigserial primary key,
  number bigint not null unique,
  hash text not null unique,
  parent_hash text not null,
  timestamp timestamptz not null,
  miner text not null,
  gas_used text not null,
  gas_limit text not null,
  transaction_count integer not null,
  created_at timestamptz not null default now()
);
create index if not exists blocks_number_idx on blocks(number);
create index if not exists blocks_hash_idx on blocks(hash);
create table if not exists transactions (
  id bigserial primary key,
  hash text not null unique,
  block_number bigint not null references blocks(number) on delete cascade,
  block_hash text not null,
  transaction_index bigint not null,
  from_address text not null,
  to_address text,
  value_wei text not null,
  gas text not null,
  gas_price text not null,
  nonce text not null,
  input text not null,
  created_at timestamptz not null default now()
);
create index if not exists transactions_block_number_idx on transactions(block_number);
create index if not exists transactions_from_idx on transactions(from_address);
create index if not exists transactions_to_idx on transactions(to_address);
create index if not exists transactions_from_block_idx on transactions(from_address, block_number);
create index if not exists transactions_to_block_idx on transactions(to_address, block_number);
create table if not exists indexer_state (
  id bigserial primary key,
  name text not null unique,
  last_indexed_block bigint not null,
  updated_at timestamptz not null default now()
);
