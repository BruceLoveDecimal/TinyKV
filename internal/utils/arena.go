// Package utils provides shared low-level utilities for CoreDB.
package utils

import (
	"sync/atomic"
	"unsafe"
)

// nullOff is the sentinel "null pointer" value for arena offsets.
const nullOff uint32 = 0

// Arena is a bump-pointer memory allocator backed by a single []byte slab.
// All allocations are 4-byte aligned so that atomic uint32 operations on
// arena memory are safe on all Go-supported architectures.
//
// Arena is goroutine-safe for allocation; the returned byte slices are
// intended to be written once and then read concurrently.
type Arena struct {
	n   uint32 // next free offset (atomic bump pointer)
	buf []byte
}

// NewArena allocates a new Arena with the given capacity in bytes.
// Offset 0 is reserved as a null sentinel, so the usable range is [8, capacity).
func NewArena(capacity uint32) *Arena {
	return &Arena{
		n:   8, // first 8 bytes are reserved (null + alignment padding)
		buf: make([]byte, capacity),
	}
}

// alloc reserves size bytes (rounded up to 4-byte alignment) and returns
// the starting offset. Panics if the arena is exhausted.
func (a *Arena) alloc(size uint32) uint32 {
	// Round up to 4-byte boundary for safe atomic access.
	aligned := (size + 3) &^ 3
	off := atomic.AddUint32(&a.n, aligned) - aligned
	if int(off)+int(aligned) > len(a.buf) {
		panic("coredb/utils: arena out of memory")
	}
	return off
}

// Alloc returns a byte slice of exactly size bytes from the arena.
// The slice is valid for the lifetime of the Arena.
// Panics if the arena is exhausted.
func (a *Arena) Alloc(size uint32) []byte {
	off := a.alloc(size)
	return a.buf[off : off+size]
}

// putBytes copies data into the arena at off.
func (a *Arena) putBytes(off uint32, data []byte) {
	copy(a.buf[off:], data)
}

// getBytes returns a read-only view of size bytes at off.
func (a *Arena) getBytes(off, size uint32) []byte {
	return a.buf[off : off+size]
}

// getUint32 atomically loads the uint32 stored at off.
func (a *Arena) getUint32(off uint32) uint32 {
	return atomic.LoadUint32((*uint32)(unsafe.Pointer(&a.buf[off])))
}

// putUint32 atomically stores v at off.
func (a *Arena) putUint32(off, v uint32) {
	atomic.StoreUint32((*uint32)(unsafe.Pointer(&a.buf[off])), v)
}

// casUint32 atomically performs a compare-and-swap on the uint32 at off.
func (a *Arena) casUint32(off, old, new uint32) bool {
	return atomic.CompareAndSwapUint32((*uint32)(unsafe.Pointer(&a.buf[off])), old, new)
}

// Size returns the number of bytes allocated so far.
func (a *Arena) Size() uint32 { return atomic.LoadUint32(&a.n) }

// Cap returns the total capacity of the arena.
func (a *Arena) Cap() uint32 { return uint32(len(a.buf)) }
