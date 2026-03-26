// Package utils provides shared low-level utilities for CoreDB.
package utils

// Arena is a bump-pointer memory allocator used by SkipList to avoid
// per-node GC pressure. All memory is released at once when the Arena
// (and its owning MemTable) is discarded.
type Arena struct {
	// TODO: implement bump-pointer allocator over a []byte slab
}

// NewArena allocates a new Arena with the given initial capacity in bytes.
func NewArena(capacity uint32) *Arena {
	panic("not implemented")
}

// Alloc returns a byte slice of exactly size bytes from the arena.
// Panics if the arena is exhausted.
func (a *Arena) Alloc(size uint32) []byte {
	panic("not implemented")
}

// Size returns the total number of bytes allocated so far.
func (a *Arena) Size() uint32 {
	panic("not implemented")
}

// Cap returns the total capacity of the arena.
func (a *Arena) Cap() uint32 {
	panic("not implemented")
}
