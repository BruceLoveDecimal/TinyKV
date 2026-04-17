package sstable

import (
	"encoding/binary"
	"os"

	"coredb/internal/utils"
)

// Writer builds an SSTable file on disk.
//
// SSTable file layout:
//
//	[data block 0] [data block 1] ... [filter block] [index block] [footer]
//
// Footer (fixed 48 bytes):
//
//	filter_block_offset(8B) | filter_block_size(8B) |
//	index_block_offset(8B) | index_block_size(8B) |
//	reserved(8B) | magic(8B)
type Writer struct {
	file         *os.File
	blockBuilder *BlockBuilder
	keys         [][]byte // all keys buffered for bloom filter
	lastKey      []byte   // last key added to current block
	indexEntries []indexEntry
	offset       uint64
	blockSize    int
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
	f, err := os.Create(path)
	if err != nil {
		return nil, err
	}
	return &Writer{
		file:         f,
		blockBuilder: NewBlockBuilder(16),
		blockSize:    4 * 1024,
	}, nil
}

// Add appends a key-value pair. Keys must be in sorted order.
func (w *Writer) Add(key, value []byte) error {
	if w.blockBuilder.EstimatedSize() > w.blockSize {
		if err := w.flushDataBlock(); err != nil {
			return err
		}
	}
	w.blockBuilder.Add(key, value)
	w.lastKey = append(w.lastKey[:0], key...)
	// Bloom filter stores userKey (strip InternalKey trailer if present).
	uk := key
	if len(key) >= 8 {
		uk = key[:len(key)-8]
	}
	w.keys = append(w.keys, append([]byte(nil), uk...))
	return nil
}

// Finish flushes remaining data, writes filter/index/footer, and closes the file.
func (w *Writer) Finish() error {
	if err := w.flushDataBlock(); err != nil {
		return err
	}

	// Build and write filter block.
	var filterData []byte
	if len(w.keys) > 0 {
		bloom := utils.NewBloomFilter(len(w.keys), 0.01)
		for _, k := range w.keys {
			bloom.Add(k)
		}
		filterData = bloom.Encode()
	}
	filterHandle := BlockHandle{Offset: w.offset, Size: uint64(len(filterData))}
	if _, err := w.file.Write(filterData); err != nil {
		return err
	}
	w.offset += uint64(len(filterData))

	// Build and write index block.
	indexBuilder := NewBlockBuilder(1)
	for _, entry := range w.indexEntries {
		handleEnc := make([]byte, 16)
		binary.LittleEndian.PutUint64(handleEnc[0:], entry.handle.Offset)
		binary.LittleEndian.PutUint64(handleEnc[8:], entry.handle.Size)
		indexBuilder.Add(entry.separator, handleEnc)
	}
	indexData := indexBuilder.Finish()
	indexHandle := BlockHandle{Offset: w.offset, Size: uint64(len(indexData))}
	if _, err := w.file.Write(indexData); err != nil {
		return err
	}
	w.offset += uint64(len(indexData))

	// Write footer (48 bytes).
	footer := make([]byte, 48)
	binary.LittleEndian.PutUint64(footer[0:], filterHandle.Offset)
	binary.LittleEndian.PutUint64(footer[8:], filterHandle.Size)
	binary.LittleEndian.PutUint64(footer[16:], indexHandle.Offset)
	binary.LittleEndian.PutUint64(footer[24:], indexHandle.Size)
	copy(footer[40:], []byte("coredb00"))
	if _, err := w.file.Write(footer); err != nil {
		return err
	}

	return w.file.Close()
}

// flushDataBlock writes the current data block to disk and resets the builder.
func (w *Writer) flushDataBlock() error {
	if w.blockBuilder.EstimatedSize() == 0 {
		return nil
	}
	blockData := w.blockBuilder.Finish()
	if _, err := w.file.Write(blockData); err != nil {
		return err
	}
	w.indexEntries = append(w.indexEntries, indexEntry{
		separator: append([]byte(nil), w.lastKey...),
		handle:    BlockHandle{Offset: w.offset, Size: uint64(len(blockData))},
	})
	w.offset += uint64(len(blockData))
	w.blockBuilder = NewBlockBuilder(16)
	return nil
}
