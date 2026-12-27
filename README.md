# Bigredis

A Redis-like in-memory key-value store written in Go, built step by step as a project. Each stage adds a new Go concept, starting with maps and structs and building up to concurrency.

> **Status:** Work in progress. The key-value store is safe for concurrent use and has tests. The TTL store expires keys but is not yet safe for concurrent use.

## Features

### Storage engines

Both engines follow one shared interface, so the rest of the project can use either of them.

- **Key-value store**: stores string keys and values in memory.
  - Optional size limit. When the store is full, adding a new key fails, but updating an existing key still works.
  - A mutex protects every operation, so many goroutines can use it at the same time.
  - Can make an independent copy of itself.
- **TTL store**: every key expires after a set time.
  - Expired keys are removed lazily: a key is deleted the next time it is read, not by a background job.
  - An expired key behaves exactly like a missing key.

### Operations

| Operation | What it does |
| --- | --- |
| Set | Adds a key or updates its value. |
| Get | Returns the value of a key. |
| Delete | Removes a key. Does nothing if the key does not exist. |
| Keys | Lists all keys in alphabetical order. |
| Len | Returns the number of keys. |
| Incr | Adds 1 to a number stored at a key. A missing key starts at 0. The read, change and write happen under one lock, so concurrent increments are never lost. |
| Clone | Makes an independent copy of the key-value store. |

### Commands

Redis-style commands (`SET`, `GET`, `DELETE`, `KEYS`, `LEN`, `INCR`) are turned into store operations by a small dispatcher. A list of commands can be replayed against a store, for example when it starts up. Commands are replayed one at a time, in order, and the replay stops at the first command that fails.

### Middleware

Middleware wraps a store and adds behavior without changing it (the decorator pattern). Middleware can wrap other middleware, so these can be stacked:

- **Logging**: prints every operation and its result, with a timestamp.
- **Metrics**: counts calls for each operation and how often a read misses, tracks average read and write latency, and prints a report.

### Errors

| Error | When |
| --- | --- |
| Empty key | The key is an empty string. |
| Key not found | The key does not exist. |
| Store full | The store is at capacity and the key is new. |

## Getting started

### Requirements

- Go 1.25 or later

### Run

```bash
git clone https://github.com/Shriom-Trivedi/bigredis.git
cd bigredis
go run .
```

### Test

```bash
go test ./...
go test -race ./...   # with the race detector
```

## Project structure

```
.
├── main.go               # Entry point
├── command.go            # Commands, dispatcher and replay
├── errorUtils/           # Shared error values
├── middleware/           # Logging and metrics middleware
└── store/
    ├── store.go          # Shared store interface
    ├── kv/               # Key-value store and its tests
    └── ttl/              # TTL store and its tests
```

## Roadmap

The Go topics this project covers, in order:

- [x] Structs and methods
- [x] Key-value storage with maps
- [x] Test-driven development (table-driven tests)
- [x] Error handling (sentinel errors and wrapping)
- [x] Maximum storage capacity
- [x] Key expiry and TTL
- [x] Interfaces and interface composition
- [x] Logging and metrics middleware
- [x] Pointers
- [x] Store cloning
- [x] Goroutines and wait groups
- [x] Race conditions
- [x] Mutex
- [x] Read-write mutex
- [x] Channels
- [x] Context cancellation
