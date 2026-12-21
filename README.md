# Bigredis

A Redis-like in-memory key-value store written in Go, built step by step as a project. Each stage adds a new Go concept, starting with maps and structs and building up to concurrency.

> **Status:** Work in progress. The core `Store` works and has tests. The `TTLStore` (key expiry) is still being built.

## Features

### `Store`: basic key-value engine

- `Set`, `Get` and `Delete` for string keys and values
- `Keys()` returns all keys, sorted alphabetically
- `Len()` returns the number of stored keys
- Optional maximum capacity: `Set` returns `ErrStoreFull` when the store is full and the key is new. Overwriting an existing key still works.
- `SetKeyWithEncryption` stores a base64-encoded value
- Error values you can check with `errors.Is`

### `TTLStore`: keys that expire (in progress)

- Every entry has an expiry time
- Lazy eviction: an expired key is deleted when it is next read, not by a background job
- `GetWithTTL`, `Delete`, `Len`

## Getting started

### Requirements

- Go 1.24 or later

### Clone and run

```bash
git clone https://github.com/Shriom-Trivedi/bigredis.git
cd bigredis
go run .
```

### Run the tests

```bash
go test ./...
go test -v ./...      # verbose output
go test -race ./...   # with the race detector (useful once concurrency is added)
```

## Usage

```go
store := NewStore(2) // capacity of 2 keys; use 0 for no limit

_ = store.Set("A", "John Doe")
_ = store.Set("B", "Ramesh Lalwani")

if err := store.Set("C", "Jane Doe"); errors.Is(err, ErrStoreFull) {
    fmt.Println(err) // Set("C"): Store is full.
}

val, err := store.Get("A")   // "John Doe", nil
_, err = store.Get("missing") // ErrKeyNotFound

store.Delete("A")
fmt.Println(store.Keys()) // [B]
```

## API reference

| Method | Description |
| --- | --- |
| `NewStore(maxSize int) *Store` | Creates a store. `maxSize` of `0` means no limit. |
| `Set(key, value string) error` | Adds or updates a key. Returns `ErrEmptyKey` or `ErrStoreFull`. |
| `Get(key string) (string, error)` | Reads a key. Returns `ErrEmptyKey` or `ErrKeyNotFound`. |
| `Delete(key string)` | Removes a key. Does nothing if the key does not exist. |
| `Keys() []string` | Returns all keys in alphabetical order. |
| `Len() int` | Returns the number of keys. |
| `SetKeyWithEncryption(key, val string) (string, error)` | Stores `val` base64-encoded and returns the stored value. |

### Errors

Defined in [errors.go](errors.go):

| Error | When |
| --- | --- |
| `ErrEmptyKey` | The key is an empty string. |
| `ErrKeyNotFound` | The key does not exist. |
| `ErrStoreFull` | The store is at capacity and the key is new. |

## Project structure

```
.
├── main.go         # Example program
├── store.go        # Store: the basic key-value engine
├── store_test.go   # Tests for Store
├── ttl_store.go    # TTLStore: engine with expiring keys (in progress)
├── errors.go       # Shared error values
└── go.mod
```

## Roadmap

The Go topics this project covers, in order:

- [x] Structs and methods
- [x] Key-value storage with maps
- [x] Test-driven development (table-driven tests)
- [x] Error handling (sentinel errors, wrapping with `%w`)
- [x] Maximum storage capacity
- [ ] Key expiry and TTL
- [ ] Interfaces and interface composition
- [ ] Metrics middleware
- [ ] Pointers
- [ ] Store cloning
- [ ] Goroutines and synchronization
- [ ] Race conditions
- [ ] `sync.Mutex` and `sync.RWMutex`
- [ ] Channels
- [ ] Context cancellation
