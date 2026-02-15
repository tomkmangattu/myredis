# myredis

A minimal Redis server built from scratch in Go — for learning how Redis works under the hood. Connects with `redis-cli`, zero external dependencies.

## Supported Commands

`PING` · `ECHO` · `SET` · `GET` · `INFO` · `DBSIZE` · `FLUSHDB` · `COMMAND`

## Quick Start

```bash
go run main.go              # starts on :6378
```

```bash
redis-cli -p 6378
127.0.0.1:6378> SET name "Tom"
OK
127.0.0.1:6378> GET name
"Tom"
```

## How It Works

TCP server → RESP protocol parser → command router → in-memory store (`sync.RWMutex` + `map[string]*Entry`) → RESP writer → response back to client. One goroutine per connection, passive key expiration, graceful shutdown on SIGINT/SIGTERM.

## Limitations

Learning project — no persistence, no pub/sub, no transactions, no replication, no active expiration. Only a small subset of Redis commands are implemented.