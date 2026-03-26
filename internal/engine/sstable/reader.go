package sstable

import (
	"coredb/internal/utils"
	"os"
)

// Reader provides random and sequential read access to an SSTable file.
type Reader struct {
	file        *os.File
	fileNum     uint64
	fileSize    int64
	indexBlock  *Block
	filterBlock *utils.BloomFilter
	cache       *utils.BlockCache
}

// OpenReader opens an existing SSTable file for reading.
func OpenReader(path string, fileNum uint64, cache *utils.BlockCache) (*Reader, error) {
	panic("not implemented")
}

// Get looks up key in the SSTable.
// Returns the value, true if found; or nil, false if not present.
func (r *Reader) Get(key []byte) ([]byte, bool, error) {
	panic("not implemented")
}

// NewIterator returns an iterator over all entries in the SSTable.
func (r *Reader) NewIterator() *SSTableIterator {
	panic("not implemented")
}

// Close releases the file handle.
func (r *Reader) Close() error {
	panic("not implemented")
}

// readBlock loads a data block from disk (or cache) by its BlockHandle.
func (r *Reader) readBlock(handle BlockHandle) (*Block, error) {
	panic("not implemented")
}

// SSTableIterator iterates over an entire SSTable using the index block.
type SSTableIterator struct {
	reader     *Reader
	indexIter  *BlockIterator
	dataIter   *BlockIterator
}

func (it *SSTableIterator) Valid() bool        { panic("not implemented") }
func (it *SSTableIterator) Key() []byte        { panic("not implemented") }
func (it *SSTableIterator) Value() []byte      { panic("not implemented") }
func (it *SSTableIterator) Next()              { panic("not implemented") }
func (it *SSTableIterator) SeekToFirst()       { panic("not implemented") }
func (it *SSTableIterator) Seek(key []byte)    { panic("not implemented") }
