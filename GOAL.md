# goliteDB 12-Hour Build Plan

### Hour 0-1 — CLI Shell

- [x] Implement basic REPL loop
- [x] Parse commands (`SET`, `GET`, `DELETE`, `EXIT`)
- [x] Print responses

### Hour 1-3 — Memtable (In-Memory DB)

- [x] Create in-memory key-value store (map)
- [x] Implement `SET`
- [x] Implement `GET`
- [x] Implement `DELETE`

### Hour 3-5 — WAL (Crash Recovery)

- [x] Append operations to log file
- [x] Flush (fsync) on write
- [x] Replay log on startup

### Hour 5-8 — SSTable Persistence

- [x] Detect memtable size threshold
- [x] Flush memtable to disk
- [x] Write sorted key-value pairs
- [x] Clear memtable after flush

### Hour 8-10 — Index + Disk Reads

- [ ] Build in-memory sparse index
- [x] Implement binary search on SSTable
- [x] Read values from disk

### Hour 10-12 — Compaction

- [x] Merge multiple SSTables
- [x] Remove deleted keys
- [x] Replace old files safely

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

- fsync vs buffered writes
- append-only durability
- crash recovery
- immutable storage
- indexing strategy
- compaction
- IO patterns (sequential vs random)
- database tradeoffs
