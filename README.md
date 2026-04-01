# Cache Server

A lightweight, in-memory cache server written in Go with support for multiple eviction strategies, a clean REST API, and thread-safe concurrent access.

---

## Features

### Eviction Strategies
- **LRU (Least Recently Used)** — Evicts the item that was accessed least recently. Implemented using a doubly-linked list + hash map for O(1) get, put, and delete.
- **LFU (Least Frequently Used)** — Evicts the item accessed least frequently. Ties are broken by recency. Implemented using frequency-bucketed doubly-linked lists for O(1) operations.
- **Runtime strategy switching** — Switch between LRU and LFU without restarting the server via a dedicated API endpoint.

### TTL (Time-To-Live)
- Keys will automatically expire after a configurable duration.
- Expired entries will be evicted lazily on access and/or via a background sweeper.

### REST API
- Full CRUD operations over HTTP: `GET`, `PUT`, `DELETE`.
- JSON request and response bodies.
- Structured API responses with message and data fields.

### Thread Safety
- All cache operations are protected by a `sync.RWMutex`.
- Safe for concurrent reads and writes.

### Clean Architecture
- `cache.Cache` interface decouples the eviction strategy from the HTTP layer.
- Swapping strategies at runtime preserves the handler without restart.

---

## Project Structure

```
cache-server/
├── main.go               # Entry point, router setup
├── api/
│   └── handler.go        # HTTP handlers, strategy switching
├── cache/
│   └── cache.go          # Cache interface
├── lru/
│   └── lru-cache.go      # LRU implementation
├── lfu/
│   └── lfu-cache.go      # LFU implementation
└── response/
    └── api_response.go   # Shared API response struct
```

---

## Getting Started

### Prerequisites
- Go 1.21+

### Run

```bash
go run main.go
```

Server starts on `http://localhost:8080`.

---

## API Reference

### Get a value

```
GET /cache/{key}
```

**Response**
```json
{
  "message": "key found",
  "data": "your-value"
}
```

Returns `404` if the key does not exist.

---

### Set a value

```
PUT /cache
Content-Type: application/json

{
  "key": "username",
  "value": "alice"
}
```

**Response**
```json
{
  "message": "key set successfully",
  "data": null
}
```

---

### Delete a value

```
DELETE /cache/{key}
```

**Response**
```json
{
  "message": "key deleted",
  "data": null
}
```

Returns `404` if the key does not exist.

---

### Switch eviction strategy

```
POST /cache/strategy
Content-Type: application/json

{
  "type": "LFU",
  "capacity": 50
}
```

Supported types: `LRU`, `LFU`. Switching resets the cache.

**Response**
```json
{
  "message": "strategy switched to LFU",
  "data": null
}
```

---

## Design Notes

- **LRU** uses a doubly-linked list where the head is most recent and the tail is least recent. On `Get` or `Put`, the node is moved to the front. On overflow, the tail is evicted.
- **LFU** maintains a map of `frequency → linked list of keys`. A global `minFreq` pointer enables O(1) eviction. On `Get` or `Put`, the key's frequency bucket is updated.
- The `cache.Cache` interface (`Get`, `Put`, `Delete`) is the only contract the HTTP layer depends on, making it straightforward to plug in new strategies.
