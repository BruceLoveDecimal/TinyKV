package utils

import (
	"bytes"
	"math"
	"math/rand"
	"sync/atomic"
)

// SkipList is a lock-free probabilistic ordered data structure backed by an Arena.
//
// Concurrency model:
//   - Multiple goroutines may call Put concurrently; each level is linked via CAS.
//   - Multiple goroutines may call Get or iterate concurrently with writers.
//   - Nodes are never physically deleted (tombstones live in the value).
//
// Node memory layout in the Arena (all fields uint32, 4-byte aligned):
//
//	+0   keyOff   uint32   offset of key bytes in arena
//	+4   keyLen   uint32   length of key bytes
//	+8   valOff   uint32   offset of value bytes in arena
//	+12  valLen   uint32   length of value bytes
//	+16  height   uint32   tower height for this node
//	+20  tower[0] uint32   level-0 next pointer (atomic CAS target)
//	+24  tower[1] uint32
//	     ...
//	+20+4*(height-1)  tower[height-1]
const (
	maxHeight = 20

	// heightProb: probability of advancing to the next level ≈ 25%.
	// A random uint32 <= heightProb passes the coin flip.
	heightProb = uint32(math.MaxUint32 / 4)

	// Node header field offsets (relative to node base offset).
	nfKeyOff    = 0
	nfKeyLen    = 4
	nfValOff    = 8
	nfValLen    = 12
	nfHeight    = 16
	nfTowerBase = 20
)

// nodeSize returns the total byte size of a node with the given tower height.
func nodeSize(height uint32) uint32 {
	return nfTowerBase + height*4
}

// SkipList is safe for concurrent use by multiple goroutines.
type SkipList struct {
	height uint32 // current max height in use (atomic)
	head   uint32 // arena offset of the sentinel head node
	arena  *Arena
	cmp    func(a, b []byte) int
}

// NewSkipList creates a SkipList backed by arena using bytes.Compare as the
// key comparator. For InternalKey ordering pass NewSkipListWithCmp instead.
func NewSkipList(arena *Arena) *SkipList {
	return NewSkipListWithCmp(arena, bytes.Compare)
}

// NewSkipListWithCmp creates a SkipList with a custom comparator.
// cmp must satisfy the same contract as bytes.Compare.
func NewSkipListWithCmp(arena *Arena, cmp func(a, b []byte) int) *SkipList {
	sl := &SkipList{arena: arena, cmp: cmp}
	// Allocate sentinel head with max height; key/value are empty (offset 0 = null).
	sl.head = sl.allocNode(nil, nil, maxHeight)
	atomic.StoreUint32(&sl.height, 1)
	return sl
}

// --------------------------------------------------------------------------
// Node helpers
// --------------------------------------------------------------------------

// allocNode allocates a new node in the arena and writes its header.
// Key and value bytes are copied into contiguous memory within the same
// allocation to avoid interleaving with concurrent allocators.
func (s *SkipList) allocNode(key, val []byte, height uint32) uint32 {
	keyLen := uint32(len(key))
	valLen := uint32(len(val))
	total := nodeSize(height) + keyLen + valLen
	nodeOff := s.arena.alloc(total)

	keyOff := nodeOff + nodeSize(height)
	if keyLen > 0 {
		s.arena.putBytes(keyOff, key)
	}

	valOff := keyOff + keyLen
	if valLen > 0 {
		s.arena.putBytes(valOff, val)
	}

	s.arena.putUint32(nodeOff+nfKeyOff, keyOff)
	s.arena.putUint32(nodeOff+nfKeyLen, keyLen)
	s.arena.putUint32(nodeOff+nfValOff, valOff)
	s.arena.putUint32(nodeOff+nfValLen, valLen)
	s.arena.putUint32(nodeOff+nfHeight, height)
	// tower is zero-initialised by Arena (Go's make zeroes the slab).

	return nodeOff
}

func (s *SkipList) nodeKey(nodeOff uint32) []byte {
	off := s.arena.getUint32(nodeOff + nfKeyOff)
	ln := s.arena.getUint32(nodeOff + nfKeyLen)
	if ln == 0 {
		return nil
	}
	return s.arena.getBytes(off, ln)
}

func (s *SkipList) nodeVal(nodeOff uint32) []byte {
	off := s.arena.getUint32(nodeOff + nfValOff)
	ln := s.arena.getUint32(nodeOff + nfValLen)
	if ln == 0 {
		return nil
	}
	return s.arena.getBytes(off, ln)
}

// towerOff returns the arena offset of tower[level] for the node at nodeOff.
func (s *SkipList) towerOff(nodeOff, level uint32) uint32 {
	return nodeOff + nfTowerBase + level*4
}

func (s *SkipList) getNext(nodeOff, level uint32) uint32 {
	return s.arena.getUint32(s.towerOff(nodeOff, level))
}

func (s *SkipList) setNext(nodeOff, level, next uint32) {
	s.arena.putUint32(s.towerOff(nodeOff, level), next)
}

func (s *SkipList) casNext(nodeOff, level, old, new uint32) bool {
	return s.arena.casUint32(s.towerOff(nodeOff, level), old, new)
}

// --------------------------------------------------------------------------
// Probabilistic height
// --------------------------------------------------------------------------

func randomHeight() uint32 {
	h := uint32(1)
	for h < maxHeight && rand.Uint32() <= heightProb {
		h++
	}
	return h
}

// --------------------------------------------------------------------------
// Put
// --------------------------------------------------------------------------

// Put inserts key→value into the skip list.
//
// Concurrent callers are safe: each level is linked with a CAS; on failure
// the affected level's predecessor/successor is re-scanned and retried
// without disturbing already-linked levels.
func (s *SkipList) Put(key, value []byte) {
	height := randomHeight()

	// Raise the list height if our node is taller than the current max.
	for {
		h := atomic.LoadUint32(&s.height)
		if height <= h {
			break
		}
		if atomic.CompareAndSwapUint32(&s.height, h, height) {
			break
		}
	}

	nodeOff := s.allocNode(key, value, height)

	// preds[i] = the last node at level i whose key < key (will be our predecessor).
	// succs[i] = preds[i]'s level-i next (will be our successor).
	var preds, succs [maxHeight]uint32
	s.findSplice(key, height, &preds, &succs)

	for level := uint32(0); level < height; level++ {
		for {
			// Point our tower[level] at the expected successor before CAS.
			s.setNext(nodeOff, level, succs[level])

			if s.casNext(preds[level], level, succs[level], nodeOff) {
				break // level linked successfully
			}

			// CAS failed: a concurrent writer changed preds[level].
			// Re-scan only this level (lower levels are already correct).
			s.findSpliceAtLevel(key, level, &preds, &succs)
		}
	}
}

// findSplice fills preds and succs for all levels up to the current height.
func (s *SkipList) findSplice(key []byte, height uint32, preds, succs *[maxHeight]uint32) {
	cur := s.head
	for level := int(height) - 1; level >= 0; level-- {
		s.scanLevel(key, uint32(level), &cur, &(*preds)[level], &(*succs)[level])
	}
}

// findSpliceAtLevel re-scans a single level starting from the current preds[level].
func (s *SkipList) findSpliceAtLevel(key []byte, level uint32, preds, succs *[maxHeight]uint32) {
	cur := s.head
	s.scanLevel(key, level, &cur, &(*preds)[level], &(*succs)[level])
}

// scanLevel advances cur rightward on level until it reaches the largest node
// whose key < key, then writes pred=cur and succ=cur.next[level].
func (s *SkipList) scanLevel(key []byte, level uint32, cur *uint32, pred, succ *uint32) {
	for {
		next := s.getNext(*cur, level)
		if next == nullOff {
			break
		}
		if s.cmp(s.nodeKey(next), key) < 0 {
			*cur = next
		} else {
			break
		}
	}
	*pred = *cur
	*succ = s.getNext(*cur, level)
}

// --------------------------------------------------------------------------
// Get
// --------------------------------------------------------------------------

// Get returns the value for key and true, or nil and false if not found.
// Get is safe for concurrent use with Put and other Gets.
func (s *SkipList) Get(key []byte) ([]byte, bool) {
	h := atomic.LoadUint32(&s.height)
	cur := s.head
	for level := int(h) - 1; level >= 0; level-- {
		for {
			next := s.getNext(cur, uint32(level))
			if next == nullOff {
				break
			}
			c := s.cmp(s.nodeKey(next), key)
			if c < 0 {
				cur = next
			} else if c == 0 {
				return s.nodeVal(next), true
			} else {
				break
			}
		}
	}
	return nil, false
}

// --------------------------------------------------------------------------
// Iterator
// --------------------------------------------------------------------------

// NewIterator returns an iterator positioned before the first entry.
// The iterator is not safe for concurrent modification.
func (s *SkipList) NewIterator() *SkipListIterator {
	return &SkipListIterator{sl: s, cur: nullOff}
}

// SkipListIterator iterates over a SkipList in ascending key order via level-0.
type SkipListIterator struct {
	sl  *SkipList
	cur uint32 // current node offset; nullOff means "not positioned"
}

// Valid returns true when the iterator is positioned at a valid entry.
func (it *SkipListIterator) Valid() bool { return it.cur != nullOff }

// Key returns the key at the current position. Only call when Valid() is true.
func (it *SkipListIterator) Key() []byte { return it.sl.nodeKey(it.cur) }

// Value returns the value at the current position. Only call when Valid() is true.
func (it *SkipListIterator) Value() []byte { return it.sl.nodeVal(it.cur) }

// Next advances the iterator to the next entry in key order.
func (it *SkipListIterator) Next() {
	it.cur = it.sl.getNext(it.cur, 0)
}

// SeekToFirst positions the iterator at the smallest key.
func (it *SkipListIterator) SeekToFirst() {
	it.cur = it.sl.getNext(it.sl.head, 0)
}

// Seek positions the iterator at the first key >= target.
func (it *SkipListIterator) Seek(target []byte) {
	h := atomic.LoadUint32(&it.sl.height)
	cur := it.sl.head
	for level := int(h) - 1; level >= 0; level-- {
		for {
			next := it.sl.getNext(cur, uint32(level))
			if next == nullOff {
				break
			}
			if it.sl.cmp(it.sl.nodeKey(next), target) < 0 {
				cur = next
			} else {
				break
			}
		}
	}
	// cur is the largest node < target; its level-0 successor is >= target.
	it.cur = it.sl.getNext(cur, 0)
}

// Close releases the iterator. It is a no-op for SkipListIterator.
func (it *SkipListIterator) Close() error { return nil }
