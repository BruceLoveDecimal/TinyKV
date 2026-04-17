// Package sstable handles SSTable file construction and reading.
package sstable

import (
	"bytes"
	"encoding/binary"
	"errors"

	"coredb/internal/utils"
)

// BlockBuilder builds a single data block.
//
// Data block layout:
//
//	[entry_0 | entry_1 | ... | entry_n | restarts (4B each) | num_restarts (4B)]
//
// Each entry:
//
//	shared_key_len (varint) | unshared_key_len (varint) | value_len (varint)
//	| unshared_key | value
type BlockBuilder struct {
	buf             []byte
	restarts        []uint32
	counter         int
	lastKey         []byte
	restartInterval int
}

// NewBlockBuilder creates a BlockBuilder with the given restart interval.
func NewBlockBuilder(restartInterval int) *BlockBuilder {
	if restartInterval <= 0 {
		restartInterval = 16
	}
	return &BlockBuilder{
		restartInterval: restartInterval,
		restarts:        []uint32{0},
	}
}

// Add appends a key-value pair. Keys must be added in sorted order.
func (b *BlockBuilder) Add(key, value []byte) {
	shared := 0
	if b.counter < b.restartInterval {
		for shared < len(key) && shared < len(b.lastKey) && key[shared] == b.lastKey[shared] {
			shared++
		}
	} else {
		b.restarts = append(b.restarts, uint32(len(b.buf)))
		b.counter = 0
	}

	nonShared := len(key) - shared

	b.buf = utils.PutVarint(b.buf, uint64(shared))
	b.buf = utils.PutVarint(b.buf, uint64(nonShared))
	b.buf = utils.PutVarint(b.buf, uint64(len(value)))
	b.buf = append(b.buf, key[shared:]...)
	b.buf = append(b.buf, value...)

	b.lastKey = append(b.lastKey[:0], key...)
	b.counter++
}

// Finish serialises the block and returns the raw bytes.
func (b *BlockBuilder) Finish() []byte {
	for _, r := range b.restarts {
		var tmp [4]byte
		binary.LittleEndian.PutUint32(tmp[:], r)
		b.buf = append(b.buf, tmp[:]...)
	}
	var tmp [4]byte
	binary.LittleEndian.PutUint32(tmp[:], uint32(len(b.restarts)))
	b.buf = append(b.buf, tmp[:]...)
	return b.buf
}

// EstimatedSize returns the current unfinished size of the block.
func (b *BlockBuilder) EstimatedSize() int {
	return len(b.buf) + len(b.restarts)*4 + 4
}

// Block is a decoded, read-only data block.
type Block struct {
	data     []byte
	restarts []uint32
}

// DecodeBlock parses a raw block byte slice.
func DecodeBlock(data []byte) (*Block, error) {
	if len(data) < 4 {
		return nil, errors.New("block too short")
	}
	numRestarts := binary.LittleEndian.Uint32(data[len(data)-4:])
	if numRestarts == 0 {
		return nil, errors.New("invalid zero restarts")
	}
	restartOffset := len(data) - 4 - int(numRestarts)*4
	if restartOffset < 0 {
		return nil, errors.New("bad block restarts")
	}
	restarts := make([]uint32, numRestarts)
	for i := range restarts {
		restarts[i] = binary.LittleEndian.Uint32(data[restartOffset+i*4:])
	}
	return &Block{data: data[:restartOffset], restarts: restarts}, nil
}

// NewIterator returns an iterator over the block's entries.
func (b *Block) NewIterator() *BlockIterator {
	return &BlockIterator{block: b}
}

// BlockIterator iterates over entries within a single Block.
type BlockIterator struct {
	block  *Block
	offset int
	key    []byte
	value  []byte
	valid  bool
}

func (it *BlockIterator) Valid() bool { return it.valid }
func (it *BlockIterator) Key() []byte { return it.key }
func (it *BlockIterator) Value() []byte {
	return it.value
}

func (it *BlockIterator) Next() {
	if !it.valid {
		return
	}
	it.nextEntry()
}

func (it *BlockIterator) SeekToFirst() {
	it.offset = 0
	it.key = nil
	it.nextEntry()
}

func (it *BlockIterator) Seek(target []byte) {
	// Binary search in restart array to find the last restart point whose key < target.
	left, right := 0, len(it.block.restarts)
	for left < right {
		mid := (left + right) / 2
		midOffset := int(it.block.restarts[mid])
		midKey := it.readKeyAt(midOffset)
		if bytes.Compare(midKey, target) < 0 {
			left = mid + 1
		} else {
			right = mid
		}
	}

	var startOffset int
	if left > 0 {
		startOffset = int(it.block.restarts[left-1])
	} else {
		startOffset = 0
	}

	it.offset = startOffset
	it.key = nil
	it.nextEntry()
	for it.valid && bytes.Compare(it.key, target) < 0 {
		it.nextEntry()
	}
}

// Close releases the iterator. It is a no-op for BlockIterator.
func (it *BlockIterator) Close() error { return nil }

// readKeyAt parses the key at the given offset (without advancing the iterator).
// It assumes the entry is a restart point (shared prefix = 0) for simplicity.
func (it *BlockIterator) readKeyAt(offset int) []byte {
	data := it.block.data[offset:]
	_, n1 := utils.DecodeVarint(data)
	nonShared64, n2 := utils.DecodeVarint(data[n1:])
	_, n3 := utils.DecodeVarint(data[n1+n2:])
	total := n1 + n2 + n3
	nonShared := int(nonShared64)
	return data[total : total+nonShared]
}

func (it *BlockIterator) nextEntry() {
	if it.offset >= len(it.block.data) {
		it.valid = false
		return
	}
	data := it.block.data[it.offset:]
	shared64, n1 := utils.DecodeVarint(data)
	nonShared64, n2 := utils.DecodeVarint(data[n1:])
	valueLen64, n3 := utils.DecodeVarint(data[n1+n2:])
	shared := int(shared64)
	nonShared := int(nonShared64)
	valueLen := int(valueLen64)
	total := n1 + n2 + n3

	key := make([]byte, shared+nonShared)
	copy(key, it.key[:shared])
	copy(key[shared:], data[total:total+nonShared])
	it.key = key
	it.value = data[total+nonShared : total+nonShared+valueLen]
	it.offset += total + nonShared + valueLen
	it.valid = true
}
