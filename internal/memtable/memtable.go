package memtable

const Tombstone = "__TOMBSTONE__"

// MemTable represents the in-memory key-value store
type MemTable struct {
	data map[string]string
	size int
}

// New creates and initializes a new MemTable
func New() *MemTable {
	return &MemTable{
		data: make(map[string]string),
	}
}

func (m *MemTable) Size() int {
	return m.size
}

// Set inserts or updates a key-value pair
func (m *MemTable) Set(key string, value string) {

	oldValue, exists := m.data[key]

	if exists {
		// subtract old value size
		m.size -= len(oldValue)
	} else {
		// new key -> add key size
		m.size += len(key)
	}

	// add new value size
	m.size += len(value)

	m.data[key] = value
}

// Get retrives a value for a given key
// Second return value indicates whether key exists.
func (m *MemTable) Get(key string) (string, bool) {
	val, ok := m.data[key]
	if !ok {
		return "", false
	}

	if val == Tombstone {
		return "", false
	}

	return val, true
}

// Delete removes a key  from the memtable
func (m *MemTable) Delete(key string) {
	oldValue, exists := m.data[key]

	if exists {
		// adjust size (remove old value size only)
		m.size -= len(oldValue)
	} else {
		// new key being marked deleted → add key size
		m.size += len(key)
	}

	// add tombstone value size
	m.size += len(Tombstone)

	m.data[key] = Tombstone
}

// Snapshot returns a copy of current data.
func (m *MemTable) Snapshot() map[string]string {
	copyData := make(map[string]string, len(m.data))
	for k, v := range m.data {
		copyData[k] = v
	}

	return copyData
}

// Reset clears the memtable
func (m *MemTable) Reset() {
	m.data = make(map[string]string)
	m.size = 0
}
