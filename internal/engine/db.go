// Package engine implements the core LSM-tree storage engine.
package engine

import "coredb/internal/utils"

// Options holds configuration for opening a DB.
type Options struct {
	DirPath       string
	MemTableSize  uint64 // bytes before flushing to L0
	BlockCacheSize int64
	// TODO: compaction options, WAL options, TTL settings, etc.
}

// DB is the main database handle. It is safe for concurrent use.
type DB struct {
	opts   Options
	mem    *MemTable          // active memtable
	imm    []*MemTable        // immutable memtables awaiting flush
	cache  *utils.BlockCache
	// TODO: manifest, compaction state, WAL, snapshot list
}

// Open creates or opens a DB at the given directory.
func Open(opts Options) (*DB, error) {
	panic("not implemented")
}

// Close flushes pending writes and releases all resources.
func (db *DB) Close() error {
	panic("not implemented")
}

// Get retrieves the value for userKey at the latest committed sequence number.
// Returns ErrKeyNotFound if the key does not exist.
func (db *DB) Get(userKey []byte) ([]byte, error) {
	panic("not implemented")
}

// Put writes a key-value pair.
func (db *DB) Put(userKey, value []byte) error {
	panic("not implemented")
}

// Delete writes a tombstone for userKey.
func (db *DB) Delete(userKey []byte) error {
	panic("not implemented")
}

// NewIterator returns a merged iterator over all levels at the current snapshot.
func (db *DB) NewIterator() Iterator {
	panic("not implemented")
}
