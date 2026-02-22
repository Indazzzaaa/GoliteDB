## goliteDB Go Coding Conventions

### 1. Naming Rules

#### Packages

- short, lowercase, single word
- no underscores
- describes purpose

Examples:

- `storage`
- `wal`
- `memtable`
- `sstable`

#### Files

- lowercase
- words separated by `_`

Examples:

- `wal_writer.go`
- `memtable_flush.go`

#### Variables

- short but meaningful
- avoid abbreviations unless common

Good:

```go
key, value, err, file, offset
```

Bad:

```go
k, v, e, f1, tmp2
```

#### Exported vs Private

- Capital letter = public
- lowercase = private

Rule:

> Everything internal to DB stays private unless absolutely necessary

---

### 2. Error Handling

Never ignore errors.

Bad:

```go
file.Write(data)
```

Good:

```go
_, err := file.Write(data)
if err != nil {
    return err
}
```

Rules:

- return errors upward
- do not panic for normal failures
- panic only for impossible states (corruption)

---

### 3. Function Design

Each function must do **one job only**

Bad:

```
SaveAndFlushAndIndexAndLog()
```

Good:

```
writeWAL()
updateMemtable()
flushIfNeeded()
```

Functions should usually be < 40 lines.

---

### 4. Struct Design

Prefer small structs with clear responsibility.

```go
type MemTable struct {
    data map[string]string
    size int
}
```

Avoid “god structs”.

---

### 5. Logging

Use logs for system state, not debugging prints.

Allowed:

```go
log.Println("WAL replay complete")
```

Avoid:

```go
fmt.Println("hello debugging")
```

---

### 6. File Safety Rules (Critical for DB)

Always:

- open files with explicit flags
- close files with defer
- sync after durability operations

```go
file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0644)
if err != nil { return err }
defer file.Close()
```

---

### 7. Deterministic Behavior

Database code must never rely on randomness or map iteration order.

Always sort before writing to disk.

---

### 8. Comments

Explain **why** , not what.

Bad:

```go
// increment i
i++
```

Good:

```go
// offset points to next record start in SSTable
offset += recordSize
```

---

### 9. Formatting

Always run:

```bash
go fmt ./...
```

Code should compile clean:

```bash
go vet ./...
```

---

### 10. Commit Discipline

Each feature = one commit

Examples:

- `repl: add command parser`
- `memtable: implement set/get`
- `wal: add append logging`
