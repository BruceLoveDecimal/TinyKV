// Package sstable handles SSTable file construction and reading.
package sstable

// BlockBuilder builds a single data block.
//
// Data block layout:
//   [entry_0 | entry_1 | ... | entry_n | restarts (4B each) | num_restarts (4B)]
//
// Each entry:
//   shared_key_len (varint) | unshared_key_len (varint) | value_len (varint)
//   | unshared_key | value
type BlockBuilder struct {
	// TODO: buffer, restart points, prefix-compression counter
}

// NewBlockBuilder creates a BlockBuilder with the given restart interval.
func NewBlockBuilder(restartInterval int) *BlockBuilder {
	panic("not implemented")
}

// Add appends a key-value pair. Keys must be added in sorted order.
func (b *BlockBuilder) Add(key, value []byte) {
	panic("not implemented")
}

// Finish serialises the block and returns the raw bytes.
func (b *BlockBuilder) Finish() []byte {
	panic("not implemented")
}

// EstimatedSize returns the current unfinished size of the block.
func (b *BlockBuilder) EstimatedSize() int {
	panic("not implemented")
}

// Block is a decoded, read-only data block.
type Block struct {
	data     []byte
	restarts []uint32
}

// DecodeBlock parses a raw block byte slice.
func DecodeBlock(data []byte) (*Block, error) {
	panic("not implemented")
}

// NewIterator returns an iterator over the block's entries.
func (b *Block) NewIterator() *BlockIterator {
	panic("not implemented")
}

// BlockIterator iterates over entries within a single Block.
type BlockIterator struct {
	// TODO
}

func (it *BlockIterator) Valid() bool        { panic("not implemented") }
func (it *BlockIterator) Key() []byte        { panic("not implemented") }
func (it *BlockIterator) Value() []byte      { panic("not implemented") }
func (it *BlockIterator) Next()              { panic("not implemented") }
func (it *BlockIterator) SeekToFirst()       { panic("not implemented") }
func (it *BlockIterator) Seek(key []byte)    { panic("not implemented") }
