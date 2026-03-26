package utils

// SkipList is a probabilistic ordered data structure backed by an Arena.
// It supports O(log n) Get / Put and O(n) iteration.
// Keys are InternalKeys (userKey + seqNum); values are raw byte slices.
type SkipList struct {
	// TODO: implement lock-free skip list using Arena allocation
}

// NewSkipList creates a new SkipList backed by the given Arena.
func NewSkipList(arena *Arena) *SkipList {
	panic("not implemented")
}

// Put inserts or overwrites the given key-value pair.
func (s *SkipList) Put(key, value []byte) {
	panic("not implemented")
}

// Get returns the value for the given key, and whether it was found.
func (s *SkipList) Get(key []byte) ([]byte, bool) {
	panic("not implemented")
}

// NewIterator returns an iterator positioned before the first entry.
func (s *SkipList) NewIterator() *SkipListIterator {
	panic("not implemented")
}

// SkipListIterator iterates over a SkipList in key order.
type SkipListIterator struct {
	// TODO
}

func (it *SkipListIterator) Valid() bool          { panic("not implemented") }
func (it *SkipListIterator) Key() []byte          { panic("not implemented") }
func (it *SkipListIterator) Value() []byte        { panic("not implemented") }
func (it *SkipListIterator) Next()                { panic("not implemented") }
func (it *SkipListIterator) SeekToFirst()         { panic("not implemented") }
func (it *SkipListIterator) Seek(target []byte)   { panic("not implemented") }
