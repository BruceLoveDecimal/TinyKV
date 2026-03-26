package sstable

import (
	"coredb/internal/utils"
	"os"
)

// Writer builds an SSTable file on disk.
//
// SSTable file layout:
//   [data block 0] [data block 1] ... [filter block] [index block] [footer]
//
// Footer (fixed 48 bytes):
//   filter_block_handle | index_block_handle | magic (8B)
type Writer struct {
	file         *os.File
	blockBuilder *BlockBuilder
	bloom        *utils.BloomFilter
	indexEntries []indexEntry
	offset       uint64
	// TODO: options (block size, compression, bloom bits-per-key)
}

type indexEntry struct {
	separator []byte
	handle    BlockHandle
}

// BlockHandle records the offset and size of a block within the file.
type BlockHandle struct {
	Offset uint64
	Size   uint64
}

// NewWriter opens path for writing and returns a Writer.
func NewWriter(path string) (*Writer, error) {
	panic("not implemented")
}

// Add appends a key-value pair. Keys must be in sorted order.
func (w *Writer) Add(key, value []byte) error {
	panic("not implemented")
}

// Finish flushes remaining data, writes filter/index/footer, and closes the file.
func (w *Writer) Finish() error {
	panic("not implemented")
}

// flushDataBlock writes the current data block to disk and resets the builder.
func (w *Writer) flushDataBlock() error {
	panic("not implemented")
}
