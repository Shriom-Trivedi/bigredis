# Bigredis

A Redis-like in-memory key-value store written in Go, built step by step as a project. Each stage adds a new Go concept, starting with maps and structs and building up to concurrency.

> **Status:** Work in progress. The `kv` store is safe for concurrent use and has tests. The `ttl` store expires keys but is not yet safe for concurrent use.

## Features

- **Two storage engines** behind a shared `Storer` interface
  - `kv.Store`: a plain key-value store with an optional size limit, protected by a `sync.Mutex`
  - `ttl.TTLStore`: a store where every key expires after a set time
- **Redis-style commands**: `SET`, `GET`, `DELETE`, `KEYS`, `LEN` and `INCR`, sent through a small dispatcher
- **Concurrent replay**: `RestoreOnBoot` runs a list of commands in parallel goroutines against a store
- **Atomic `INCR`**: the read, change and write happen under one lock, so concurrent increments are never lost
- **Middleware** that wraps any store (the decorator pattern)
  - Logging: prints every operation with a timestamp
  - Metrics: counts calls and cache misses, and tracks average latency
- **Clone**: makes an independent copy of a `kv.Store`
- **Error values** you can check with `errors.Is`

## Getting started

### Requirements

- Go 1.25 or later (the code uses `sync.WaitGroup.Go`; `go.mod` currently declares 1.27)

### Clone and run

```bash
git clone https://github.com/Shriom-Trivedi/bigredis.git
cd bigredis
go run .
```

The demo in `main.go` sends 1000 `INCR` commands to one key from 1000 goroutines, then prints the result. Because of the mutex, the count is always correct:

```
expected: 1000
got:      1000
```

### Run the tests

```bash
go test ./...
go test -v ./...      # verbose output
go test -race ./...   # with the race detector
```

## Usage

### Key-value store

```go
import (
    "errors"
    "fmt"

    "github.com/Shriom-Trivedi/bigredis/errorUtils"
    "github.com/Shriom-Trivedi/bigredis/store/kv"
)

s := kv.NewStore(2) // capacity of 2 keys; use 0 for no limit

_ = s.Set("A", "John Doe")
_ = s.Set("B", "Ramesh Lalwani")

if err := s.Set("C", "Jane Doe"); errors.Is(err, errorUtils.ErrStoreFull) {
    fmt.Println(err) // Set("C"): Store is full.
}

val, err := s.Get("A")    // "John Doe", nil
_, err = s.Get("missing") // ErrKeyNotFound

n, err := s.Incr("hits")  // 1, nil (a missing key starts at 0)

backup := s.Clone()       // independent copy
s.Delete("A")
fmt.Println(s.Keys())      // [B hits]
fmt.Println(backup.Keys()) // [A B hits]
```

### TTL store

```go
import "github.com/Shriom-Trivedi/bigredis/store/ttl"

s := ttl.NewTTLStore(5 * time.Second) // every key lives for 5 seconds

_ = s.Set("session", "abc123")
val, _ := s.Get("session") // "abc123"

time.Sleep(6 * time.Second)
_, err := s.Get("session") // error: the key has expired and was removed
```

Expired keys are removed lazily: a key is deleted when it is next read, not by a background job.

### Commands

```go
cmds := []Command{
    {Op: "SET", Key: "env", Value: "prod"},
    {Op: "INCR", Key: "pageviews"},
}

RestoreOnBoot(s, cmds) // runs each command in its own goroutine and waits for all of them
```

Each command runs in its own goroutine, so they can run in any order.

### Middleware

```go
import "github.com/Shriom-Trivedi/bigredis/middleware"

logged := middleware.NewLoggingMiddleware(kv.NewStore(20))
metrics := middleware.NewMetricsMiddleware(logged)

metrics.Set("k", "v")
metrics.Get("k")
metrics.Report() // prints call counts, misses and average latency
```

Middleware can wrap other middleware, so you can stack logging and metrics.

## API reference

### `Storer` interface ([store/store.go](store/store.go))

| Method | Description |
| --- | --- |
| `Set(key, value string) error` | Adds or updates a key. |
| `Get(key string) (string, error)` | Reads a key. |
| `Delete(key string)` | Removes a key. Does nothing if the key does not exist. |
| `Keys() []string` | Returns all keys in alphabetical order. |
| `Len() int` | Returns the number of keys. |
| `Incr(key string) (int, error)` | Adds 1 to a number stored as a string and returns the new value. |

### `kv.Store` ([store/kv/kv.go](store/kv/kv.go))

Implements `Storer`, plus:

| Function | Description |
| --- | --- |
| `NewStore(maxSize int) *Store` | Creates a store. `maxSize` of `0` means no limit. |
| `Clone() *Store` | Returns an independent copy of the store. |

### `ttl.TTLStore` ([store/ttl/ttl.go](store/ttl/ttl.go))

| Function | Description |
| --- | --- |
| `NewTTLStore(ttl time.Duration) *TTLStore` | Creates a store where every key expires after `ttl`. |
| `Set`, `Get`, `Delete`, `Keys`, `Len` | Same behavior as `Storer`. `Get` treats an expired key as missing. |

### Errors ([errorUtils/errors.go](errorUtils/errors.go))

| Error | When |
| --- | --- |
| `ErrEmptyKey` | The key is an empty string. |
| `ErrKeyNotFound` | The key does not exist. |
| `ErrStoreFull` | The store is at capacity and the key is new. |

## Project structure

```
.
├── main.go               # Demo: 1000 concurrent INCR commands
├── command.go            # Command type, dispatcher and RestoreOnBoot
├── errorUtils/
│   └── errors.go         # Shared error values
├── middleware/
│   ├── logging.go        # Logs every store operation
│   └── metrics.go        # Counts calls and measures latency
├── store/
│   ├── store.go          # Storer interface
│   ├── kv/
│   │   ├── kv.go         # Key-value store with mutex
│   │   └── kv_test.go
│   └── ttl/
│       ├── ttl.go        # Store with expiring keys
│       └── ttl_test.go
└── go.mod
```

## Roadmap

The Go topics this project covers, in order:

- [x] Structs and methods
- [x] Key-value storage with maps
- [x] Test-driven development (table-driven tests)
- [x] Error handling (sentinel errors, wrapping with `%w`)
- [x] Maximum storage capacity
- [x] Key expiry and TTL
- [x] Interfaces and interface composition
- [x] Logging and metrics middleware
- [x] Pointers
- [x] Store cloning
- [x] Goroutines and `sync.WaitGroup`
- [x] Race conditions
- [x] `sync.Mutex`
- [ ] `sync.RWMutex`
- [ ] Channels
- [ ] Context cancellation
