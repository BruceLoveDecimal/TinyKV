package engine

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
	// TODO: min-heap over child iterators
}

// NewMergeIterator creates a MergeIterator over the provided iterators.
// iters[0] has the highest priority (most recent, e.g. MemTable).
func NewMergeIterator(iters []Iterator) *MergeIterator {
	panic("not implemented")
}

func (m *MergeIterator) Valid() bool        { panic("not implemented") }
func (m *MergeIterator) Key() []byte        { panic("not implemented") }
func (m *MergeIterator) Value() []byte      { panic("not implemented") }
func (m *MergeIterator) Next()              { panic("not implemented") }
func (m *MergeIterator) SeekToFirst()       { panic("not implemented") }
func (m *MergeIterator) Seek(key []byte)    { panic("not implemented") }
func (m *MergeIterator) Close() error       { panic("not implemented") }
