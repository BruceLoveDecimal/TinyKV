package sstable

import (
	"bytes"
	"encoding/binary"
	"errors"
	"os"

	"coredb/internal/utils"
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
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	fi, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, err
	}
	fileSize := fi.Size()
	if fileSize < 48 {
		f.Close()
		return nil, errors.New("file too short for sstable footer")
	}

	footer := make([]byte, 48)
	if _, err := f.ReadAt(footer, fileSize-48); err != nil {
		f.Close()
		return nil, err
	}
	if string(footer[40:48]) != "coredb00" {
		f.Close()
		return nil, errors.New("bad sstable magic")
	}

	filterHandle := BlockHandle{
		Offset: binary.LittleEndian.Uint64(footer[0:8]),
		Size:   binary.LittleEndian.Uint64(footer[8:16]),
	}
	indexHandle := BlockHandle{
		Offset: binary.LittleEndian.Uint64(footer[16:24]),
		Size:   binary.LittleEndian.Uint64(footer[24:32]),
	}

	r := &Reader{
		file:     f,
		fileNum:  fileNum,
		fileSize: fileSize,
		cache:    cache,
	}

	indexBlock, err := r.readBlock(indexHandle)
	if err != nil {
		f.Close()
		return nil, err
	}
	r.indexBlock = indexBlock

	if filterHandle.Size > 0 {
		filterData := make([]byte, filterHandle.Size)
		if _, err := f.ReadAt(filterData, int64(filterHandle.Offset)); err != nil {
			f.Close()
			return nil, err
		}
		bf, err := utils.DecodeBloomFilter(filterData)
		if err != nil {
			f.Close()
			return nil, err
		}
		r.filterBlock = bf
	}

	return r, nil
}

// Get looks up key in the SSTable.
// Returns the value, true if found; or nil, false if not present.
func (r *Reader) Get(key []byte) ([]byte, bool, error) {
	if r.filterBlock != nil && !r.filterBlock.MayContain(key) {
		return nil, false, nil
	}

	it := r.indexBlock.NewIterator()
	it.Seek(key)
	if !it.Valid() {
		return nil, false, nil
	}

	handleData := it.Value()
	if len(handleData) != 16 {
		return nil, false, errors.New("bad index entry")
	}
	handle := BlockHandle{
		Offset: binary.LittleEndian.Uint64(handleData[0:8]),
		Size:   binary.LittleEndian.Uint64(handleData[8:16]),
	}

	block, err := r.readBlock(handle)
	if err != nil {
		return nil, false, err
	}
	blockIter := block.NewIterator()
	blockIter.Seek(key)
	if blockIter.Valid() {
		foundKey := blockIter.Key()
		if bytes.Equal(utils.InternalKey(foundKey).UserKey(), key) {
			return append([]byte(nil), blockIter.Value()...), true, nil
		}
	}
	return nil, false, nil
}

// NewIterator returns an iterator over all entries in the SSTable.
func (r *Reader) NewIterator() *SSTableIterator {
	return &SSTableIterator{
		reader:    r,
		indexIter: r.indexBlock.NewIterator(),
	}
}

// Close releases the file handle.
func (r *Reader) Close() error {
	if r.file != nil {
		return r.file.Close()
	}
	return nil
}

// readBlock loads a data block from disk (or cache) by its BlockHandle.
func (r *Reader) readBlock(handle BlockHandle) (*Block, error) {
	if r.cache != nil {
		if data := r.cache.Get(r.fileNum, handle.Offset); data != nil {
			return DecodeBlock(data)
		}
	}
	data := make([]byte, handle.Size)
	if _, err := r.file.ReadAt(data, int64(handle.Offset)); err != nil {
		return nil, err
	}
	if r.cache != nil {
		r.cache.Insert(r.fileNum, handle.Offset, append([]byte(nil), data...))
	}
	return DecodeBlock(data)
}

// SSTableIterator iterates over an entire SSTable using the index block.
type SSTableIterator struct {
	reader    *Reader
	indexIter *BlockIterator
	dataIter  *BlockIterator
}

func (it *SSTableIterator) Valid() bool {
	return it.dataIter != nil && it.dataIter.Valid()
}

func (it *SSTableIterator) Key() []byte {
	if it.dataIter != nil {
		return it.dataIter.Key()
	}
	return nil
}

func (it *SSTableIterator) Value() []byte {
	if it.dataIter != nil {
		return it.dataIter.Value()
	}
	return nil
}

func (it *SSTableIterator) Next() {
	if it.dataIter != nil {
		it.dataIter.Next()
		if !it.dataIter.Valid() {
			it.nextBlock()
		}
	}
}

func (it *SSTableIterator) SeekToFirst() {
	it.indexIter.SeekToFirst()
	if it.indexIter.Valid() {
		it.loadBlock()
	}
}

func (it *SSTableIterator) Seek(key []byte) {
	it.indexIter.Seek(key)
	if it.indexIter.Valid() {
		it.loadBlock()
		if it.dataIter != nil {
			it.dataIter.Seek(key)
			if !it.dataIter.Valid() {
				it.nextBlock()
			}
		}
	}
}

func (it *SSTableIterator) Close() error { return nil }

func (it *SSTableIterator) loadBlock() {
	handleData := it.indexIter.Value()
	if len(handleData) != 16 {
		it.dataIter = nil
		return
	}
	handle := BlockHandle{
		Offset: binary.LittleEndian.Uint64(handleData[0:8]),
		Size:   binary.LittleEndian.Uint64(handleData[8:16]),
	}
	block, err := it.reader.readBlock(handle)
	if err != nil {
		it.dataIter = nil
		return
	}
	it.dataIter = block.NewIterator()
	it.dataIter.SeekToFirst()
}

func (it *SSTableIterator) nextBlock() {
	it.indexIter.Next()
	if it.indexIter.Valid() {
		it.loadBlock()
	} else {
		it.dataIter = nil
	}
}
