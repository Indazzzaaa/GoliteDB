package memtable

// MemTable represents the in-memory key-value store
type MemTable struct {
	data map[string]string
}

// New creates and initializes a new MemTable
func New() *MemTable {
	return &MemTable{
		data: make(map[string]string),
	}
}

//Set inserts or updates a key-value pair
func (m *MemTable) Set(key string, value string) {

	m.data[key] = value
}

// Get retrives a value for a given key
// Second return value indicates whether key exists.
func (m *MemTable) Get(key string) (string, bool) {
	val, ok := m.data[key]
	return val, ok
}

// Delete removes a key  from the memtable
func (m *MemTable) Delete(key string) {
	delete(m.data, key)
}
