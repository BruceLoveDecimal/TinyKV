package engine

import "coredb/internal/utils"

// MemTable is the in-memory write buffer backed by a SkipList.
// Once it reaches Options.MemTableSize it becomes immutable and is
// scheduled for flush to an L0 SSTable.
type MemTable struct {
	sl    *utils.SkipList
	arena *utils.Arena
	size  uint64
}

// NewMemTable allocates a new MemTable with the given arena capacity.
func NewMemTable(arenaSize uint32) *MemTable {
	panic("not implemented")
}

// Put inserts an InternalKey/value pair.
func (m *MemTable) Put(ikey utils.InternalKey, value []byte) {
	panic("not implemented")
}

// Get looks up userKey at or below readSeq, returning the value and type.
func (m *MemTable) Get(userKey []byte, readSeq uint64) ([]byte, utils.ValueType, bool) {
	panic("not implemented")
}

// Size returns the approximate byte size consumed (used to decide when to freeze).
func (m *MemTable) Size() uint64 {
	return m.size
}

// NewIterator returns an iterator over all entries in this MemTable.
func (m *MemTable) NewIterator() *utils.SkipListIterator {
	panic("not implemented")
}
