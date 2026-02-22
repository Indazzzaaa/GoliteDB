# goliteDB 12-Hour Build Plan

### Hour 0-1 — CLI Shell

* [X] Implement basic REPL loop
* [X] Parse commands (`SET`, `GET`, `DELETE`, `EXIT`)
* [X] Print responses

### Hour 1-3 — Memtable (In-Memory DB)

* [X] Create in-memory key-value store (map)
* [X] Implement `SET`
* [X] Implement `GET`
* [X] Implement `DELETE`

### Hour 3-5 — WAL (Crash Recovery)

* [X] Append operations to log file
* [X] Flush (fsync) on write
* [X] Replay log on startup

### Hour 5-8 — SSTable Persistence

* [ ] Detect memtable size threshold
* [ ] Flush memtable to disk
* [ ] Write sorted key-value pairs
* [ ] Clear memtable after flush

### Hour 8-10 — Index + Disk Reads

* [ ] Build in-memory sparse index
* [ ] Implement binary search on SSTable
* [ ] Read values from disk

### Hour 10-12 — Compaction

* [ ] Merge multiple SSTables
* [ ] Remove deleted keys
* [ ] Replace old files safely

# What We are building?

- A single Binary which will allow us to do below operations.

  ```plaintext
  $ go run main.go
  > SET name sumant
  OK
  > GET name
  sumant
  > DELETE name
  OK
  > EXIT
  ```

## But Internally we would have

| Feature                   | Why it matters                 |
| ------------------------- | ------------------------------ |
| Persistent storage (file) | not RAM toy                    |
| Write Ahead Log (WAL)     | crash safety (real DB concept) |
| Memtable                  | fast writes                    |
| SSTable (sorted file)     | real storage engine concept    |
| Index (in-memory map)     | fast reads                     |
| Compaction                | real DB maintenance            |
| Query executor            | separation of concerns         |

## Architecture

```plaintext
          SET key value
                │
                ▼
         ┌─────────────┐
         │   WAL log   │  (append only)
         └─────────────┘
                │
                ▼
         ┌─────────────┐
         │  MemTable   │  (map[string]string)
         └─────────────┘
                │ (when full)
                ▼
         ┌─────────────┐
         │  SSTable    │ (sorted file on disk)
         └─────────────┘

Reads:
MemTable → Index → SSTable
```

## Goal Is to Learn

* fsync vs buffered writes
* append-only durability
* crash recovery
* immutable storage
* indexing strategy
* compaction
* IO patterns (sequential vs random)
* database tradeoffs
