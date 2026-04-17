package utils

import (
	"bytes"
	"math/rand"
	"sync"
)

const simpleMaxHeight = 20

// simpleNode is a regular heap-allocated skip list node.
type simpleNode struct {
	key   []byte
	value []byte
	next  []*simpleNode // next[i] = successor at level i
}

// SimpleSkipList is a straightforward skip list backed by heap-allocated nodes
// and protected by a read-write mutex.
// It is easier to read than SkipList and serves as a reference implementation.
type SimpleSkipList struct {
	mu     sync.RWMutex
	head   *simpleNode // sentinel; head.key == nil
	height int         // current max height in use
	cmp    func(a, b []byte) int
}

// NewSimpleSkipList creates a SimpleSkipList using bytes.Compare.
func NewSimpleSkipList() *SimpleSkipList {
	return NewSimpleSkipListWithCmp(bytes.Compare)
}

// NewSimpleSkipListWithCmp creates a SimpleSkipList with a custom comparator.
func NewSimpleSkipListWithCmp(cmp func(a, b []byte) int) *SimpleSkipList {
	head := &simpleNode{next: make([]*simpleNode, simpleMaxHeight)}
	return &SimpleSkipList{head: head, height: 1, cmp: cmp}
}

// randomSimpleHeight returns a random tower height in [1, simpleMaxHeight].
// Each level is added with 25% probability.
func randomSimpleHeight() int {
	h := 1
	for h < simpleMaxHeight && rand.Uint32()%4 == 0 {
		h++
	}
	return h
}

// Put inserts key→value. If the key already exists the value is overwritten.
func (s *SimpleSkipList) Put(key, value []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// update[i] = the rightmost node at level i whose key < key.
	// After insertion, update[i].next[i] will point to the new node.
	update := make([]*simpleNode, simpleMaxHeight)
	cur := s.head
	for level := s.height - 1; level >= 0; level-- {
		for cur.next[level] != nil && s.cmp(cur.next[level].key, key) < 0 {
			cur = cur.next[level]
		}
		update[level] = cur
	}

	// If the key already exists, overwrite the value in place.
	if next := update[0].next[0]; next != nil && s.cmp(next.key, key) == 0 {
		next.value = value
		return
	}

	// New node.
	h := randomSimpleHeight()
	if h > s.height {
		// New levels have no predecessor except head.
		for level := s.height; level < h; level++ {
			update[level] = s.head
		}
		s.height = h
	}

	node := &simpleNode{
		key:   key,
		value: value,
		next:  make([]*simpleNode, h),
	}
	for level := 0; level < h; level++ {
		node.next[level] = update[level].next[level]
		update[level].next[level] = node
	}
}

// Get returns the value for key and true, or nil and false if not found.
func (s *SimpleSkipList) Get(key []byte) ([]byte, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	cur := s.head
	for level := s.height - 1; level >= 0; level-- {
		for cur.next[level] != nil {
			c := s.cmp(cur.next[level].key, key)
			if c < 0 {
				cur = cur.next[level]
			} else if c == 0 {
				return cur.next[level].value, true
			} else {
				break
			}
		}
	}
	return nil, false
}

// NewSimpleIterator returns an iterator positioned before the first entry.
func (s *SimpleSkipList) NewSimpleIterator() *SimpleSkipListIterator {
	return &SimpleSkipListIterator{sl: s}
}

// SimpleSkipListIterator iterates over a SimpleSkipList in ascending key order.
// The iterator takes a read lock for its lifetime; call Close when done.
type SimpleSkipListIterator struct {
	sl  *SimpleSkipList
	cur *simpleNode
}

func (it *SimpleSkipListIterator) Valid() bool       { return it.cur != nil }
func (it *SimpleSkipListIterator) Key() []byte       { return it.cur.key }
func (it *SimpleSkipListIterator) Value() []byte     { return it.cur.value }
func (it *SimpleSkipListIterator) Next()             { it.cur = it.cur.next[0] }
func (it *SimpleSkipListIterator) SeekToFirst()      { it.cur = it.sl.head.next[0] }
func (it *SimpleSkipListIterator) Seek(target []byte) {
	it.sl.mu.RLock()
	defer it.sl.mu.RUnlock()

	cur := it.sl.head
	for level := it.sl.height - 1; level >= 0; level-- {
		for cur.next[level] != nil && it.sl.cmp(cur.next[level].key, target) < 0 {
			cur = cur.next[level]
		}
	}
	it.cur = cur.next[0]
}
