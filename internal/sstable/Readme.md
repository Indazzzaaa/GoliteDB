# Why SSTable?

- Currently our WAL keeps growing and this can lead to memory issue if it keeps growing.
- SO we integrated SSTable to solve this issue:
  - Create new SSTABLE -> Write sorted key-value paris -> Immutable once written
  - Write memtable snapshot to disk(sorted)
  - Clear memtable
  - Reset WAL(truncate)
  - continue fresh


## Flow of Read

- Get Key
  - Memtable (most recent writes)
  - SSTables (disk, newest first)
  - Create LSM tree because there will be many SSTable (where data stored in sorted order from top to bottom)


## Optimize

- Optimize how we can optimize to on-disk binary search.
