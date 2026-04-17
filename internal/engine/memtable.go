package engine

import (
	"bytes"

	"coredb/internal/utils"
)

// MemTable is the in-memory write buffer backed by a SkipList.
// Once it reaches Options.MemTableSize it becomes immutable and is
// scheduled for flush to an L0 SSTable.
type MemTable struct {
	sl    *utils.SkipList
	arena *utils.Arena
	size  uint64
}

// NewMemTable allocates a new MemTable with the given arena capacity.
// Keys are compared as InternalKeys (userKey ASC, seqNum DESC).
func NewMemTable(arenaSize uint32) *MemTable {
	arena := utils.NewArena(arenaSize)
	sl := utils.NewSkipListWithCmp(arena, utils.CompareInternalKeys)
	return &MemTable{sl: sl, arena: arena}
}

// Put inserts an InternalKey/value pair.
func (m *MemTable) Put(ikey utils.InternalKey, value []byte) {
	m.sl.Put(ikey, value)
	m.size += uint64(len(ikey) + len(value))
}

// Get looks up userKey at or below readSeq, returning the value and type.
func (m *MemTable) Get(userKey []byte, readSeq uint64) ([]byte, utils.ValueType, bool) {
	// Seek to the first key >= (userKey, readSeq). Because seqNum sorts
	// descending, this lands on the newest version whose seqNum <= readSeq.
	ikey := utils.EncodeInternalKey(userKey, readSeq, utils.TypeValue)
	it := m.sl.NewIterator()
	it.Seek(ikey)
	if !it.Valid() {
		return nil, 0, false
	}
	foundKey := utils.InternalKey(it.Key())
	if !bytes.Equal(foundKey.UserKey(), userKey) {
		return nil, 0, false
	}
	// SeqNum of found key is guaranteed <= readSeq because of the ordering.
	return it.Value(), foundKey.Type(), true
}

// Size returns the approximate byte size consumed (used to decide when to freeze).
func (m *MemTable) Size() uint64 {
	return m.size
}

// NewIterator returns an iterator over all entries in this MemTable.
func (m *MemTable) NewIterator() *utils.SkipListIterator {
	return m.sl.NewIterator()
}
