package engine

import (
	"coredb/internal/utils"
)

// Iterator is the common interface for all iterators in the engine.
type Iterator interface {
	// Valid returns true if the iterator is positioned at a valid entry.
	Valid() bool
	// Key returns the current InternalKey. Only valid when Valid() is true.
	Key() []byte
	// Value returns the current value. Only valid when Valid() is true.
	Value() []byte
	// Next advances to the next entry.
	Next()
	// SeekToFirst positions the iterator at the smallest key.
	SeekToFirst()
	// Seek positions the iterator at the first key >= target.
	Seek(target []byte)
	// Close releases resources held by the iterator.
	Close() error
}

// MergeIterator performs an n-way merge over a slice of child iterators.
// It presents the merged view in key order, honoring InternalKey sequence
// numbers so that newer versions shadow older ones.
type MergeIterator struct {
	children []Iterator
	current  int // -1 means invalid
}

// NewMergeIterator creates a MergeIterator over the provided iterators.
// iters[0] has the highest priority (most recent, e.g. MemTable).
func NewMergeIterator(iters []Iterator) *MergeIterator {
	return &MergeIterator{children: iters, current: -1}
}

func (m *MergeIterator) Valid() bool {
	return m.current >= 0 && m.children[m.current].Valid()
}

func (m *MergeIterator) Key() []byte {
	if m.current >= 0 {
		return m.children[m.current].Key()
	}
	return nil
}

func (m *MergeIterator) Value() []byte {
	if m.current >= 0 {
		return m.children[m.current].Value()
	}
	return nil
}

func (m *MergeIterator) Next() {
	if m.current < 0 {
		return
	}
	m.children[m.current].Next()
	m.findSmallest()
}

func (m *MergeIterator) SeekToFirst() {
	for _, it := range m.children {
		it.SeekToFirst()
	}
	m.findSmallest()
}

func (m *MergeIterator) Seek(key []byte) {
	for _, it := range m.children {
		it.Seek(key)
	}
	m.findSmallest()
}

func (m *MergeIterator) Close() error {
	var firstErr error
	for _, it := range m.children {
		if err := it.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

func (m *MergeIterator) findSmallest() {
	m.current = -1
	for i, it := range m.children {
		if !it.Valid() {
			continue
		}
		if m.current < 0 || utils.CompareInternalKeys(it.Key(), m.children[m.current].Key()) < 0 {
			m.current = i
		}
	}
}
