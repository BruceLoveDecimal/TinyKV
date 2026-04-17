package engine

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"

	"coredb/internal/engine/sstable"
	"coredb/internal/utils"
)

// ErrKeyNotFound is returned when a key does not exist.
var ErrKeyNotFound = errors.New("key not found")

// arenaSize is the fixed arena capacity for each MemTable. It is larger
// than MemTableSize because the SkipList has per-node overhead.
const arenaSize = 4 << 20 // 4 MiB

// Options holds configuration for opening a DB.
type Options struct {
	DirPath        string
	MemTableSize   uint64 // bytes before flushing to L0
	BlockCacheSize int64
}

func (o *Options) ensureDefaults() {
	if o.MemTableSize == 0 {
		o.MemTableSize = 4 << 20 // 4 MiB
	}
	if o.BlockCacheSize == 0 {
		o.BlockCacheSize = 8 << 20 // 8 MiB
	}
}

// DB is the main database handle. It is safe for concurrent use.
type DB struct {
	opts      Options
	mu        sync.RWMutex
	mem       *MemTable
	imm       []*MemTable
	manifest  *Manifest
	wal       *WAL
	cache     *utils.BlockCache
	seqNum    atomic.Uint64
	snapshots snapshotList
}

// Open creates or opens a DB at the given directory.
func Open(opts Options) (*DB, error) {
	opts.ensureDefaults()
	if err := os.MkdirAll(opts.DirPath, 0755); err != nil {
		return nil, err
	}

	db := &DB{
		opts:  opts,
		cache: utils.NewBlockCache(opts.BlockCacheSize),
	}

	// Open manifest.
	manifest, err := OpenManifest(opts.DirPath)
	if err != nil {
		return nil, fmt.Errorf("open manifest: %w", err)
	}
	db.manifest = manifest

	// Open WAL.
	walPath := filepath.Join(opts.DirPath, "wal")
	wal, err := OpenWAL(walPath)
	if err != nil {
		manifest.Close()
		return nil, fmt.Errorf("open wal: %w", err)
	}
	db.wal = wal

	// Create active memtable and replay WAL.
	// Arena is sized generously because the SkipList has per-node overhead.
	db.mem = NewMemTable(arenaSize)
	if err := wal.Replay(func(record []byte) error {
		return db.replayRecord(record)
	}); err != nil {
		db.Close()
		return nil, fmt.Errorf("replay wal: %w", err)
	}

	return db, nil
}

// Close flushes pending writes and releases all resources.
func (db *DB) Close() error {
	db.mu.Lock()
	defer db.mu.Unlock()

	var firstErr error
	if db.wal != nil {
		if err := db.wal.Sync(); err != nil && firstErr == nil {
			firstErr = err
		}
		if err := db.wal.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	if db.manifest != nil {
		if err := db.manifest.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

// Get retrieves the value for userKey at the latest committed sequence number.
// Returns ErrKeyNotFound if the key does not exist.
func (db *DB) Get(userKey []byte) ([]byte, error) {
	db.mu.RLock()
	mem := db.mem
	imm := make([]*MemTable, len(db.imm))
	copy(imm, db.imm)
	manifest := db.manifest
	db.mu.RUnlock()

	readSeq := db.seqNum.Load()

	// Check active memtable.
	if val, vt, ok := mem.Get(userKey, readSeq); ok {
		if vt == utils.TypeDeletion {
			return nil, ErrKeyNotFound
		}
		return val, nil
	}

	// Check immutable memtables (newest first).
	for i := len(imm) - 1; i >= 0; i-- {
		if val, vt, ok := imm[i].Get(userKey, readSeq); ok {
			if vt == utils.TypeDeletion {
				return nil, ErrKeyNotFound
			}
			return val, nil
		}
	}

	// Check SSTables through manifest.
	version := manifest.Current()
	defer version.Unref()

	for level := 0; level < maxLevels; level++ {
		files := version.Files(level)
		for i := len(files) - 1; i >= 0; i-- {
			f := files[i]
			if !keyInRange(userKey, f.Smallest, f.Largest) {
				continue
			}
			path := filepath.Join(db.opts.DirPath, sstableFileName(f.FileNum))
			reader, err := sstable.OpenReader(path, f.FileNum, db.cache)
			if err != nil {
				continue
			}
			val, found, err := reader.Get(userKey)
			reader.Close()
			if err != nil || !found {
				continue
			}
			return val, nil
		}
	}

	return nil, ErrKeyNotFound
}

// Put writes a key-value pair.
func (db *DB) Put(userKey, value []byte) error {
	seqNum := db.seqNum.Add(1) - 1
	ikey := utils.EncodeInternalKey(userKey, seqNum, utils.TypeValue)
	record := encodeLogRecord(ikey, value)

	db.mu.Lock()
	defer db.mu.Unlock()

	if err := db.wal.Write(record); err != nil {
		return fmt.Errorf("wal write: %w", err)
	}
	db.mem.Put(ikey, value)

	if db.mem.Size() >= db.opts.MemTableSize {
		if err := db.freezeMemTable(); err != nil {
			return fmt.Errorf("freeze memtable: %w", err)
		}
	}
	return nil
}

// Delete writes a tombstone for userKey.
func (db *DB) Delete(userKey []byte) error {
	seqNum := db.seqNum.Add(1) - 1
	ikey := utils.EncodeInternalKey(userKey, seqNum, utils.TypeDeletion)
	record := encodeLogRecord(ikey, nil)

	db.mu.Lock()
	defer db.mu.Unlock()

	if err := db.wal.Write(record); err != nil {
		return fmt.Errorf("wal write: %w", err)
	}
	db.mem.Put(ikey, nil)

	if db.mem.Size() >= db.opts.MemTableSize {
		if err := db.freezeMemTable(); err != nil {
			return fmt.Errorf("freeze memtable: %w", err)
		}
	}
	return nil
}

// NewIterator returns a merged iterator over all levels at the current snapshot.
func (db *DB) NewIterator() Iterator {
	db.mu.RLock()
	mem := db.mem
	imm := make([]*MemTable, len(db.imm))
	copy(imm, db.imm)
	db.mu.RUnlock()

	iters := make([]Iterator, 0, 1+len(imm))
	iters = append(iters, mem.NewIterator())
	for i := len(imm) - 1; i >= 0; i-- {
		iters = append(iters, imm[i].NewIterator())
	}

	// TODO: add SSTable iterators from manifest.
	return NewMergeIterator(iters)
}

// ---------------------------------------------------------------------------
// internal helpers
// ---------------------------------------------------------------------------

func encodeLogRecord(ikey utils.InternalKey, value []byte) []byte {
	buf := utils.PutVarint(nil, uint64(len(ikey)))
	buf = append(buf, ikey...)
	buf = utils.PutVarint(buf, uint64(len(value)))
	buf = append(buf, value...)
	return buf
}

func (db *DB) replayRecord(record []byte) error {
	ikeyLen, n1 := utils.DecodeVarint(record)
	offset := n1
	ikey := record[offset : offset+int(ikeyLen)]
	offset += int(ikeyLen)
	valueLen, n2 := utils.DecodeVarint(record[offset:])
	offset += n2
	value := record[offset : offset+int(valueLen)]

	seq := utils.InternalKey(ikey).SeqNum()
	if seq > db.seqNum.Load() {
		db.seqNum.Store(seq)
	}
	db.mem.Put(ikey, value)
	return nil
}

func (db *DB) freezeMemTable() error {
	db.imm = append(db.imm, db.mem)
	db.mem = NewMemTable(arenaSize)

	// For step 3, flush synchronously. Background flush comes in step 4.
	for len(db.imm) > 0 {
		if err := db.flushMemTable(db.imm[0]); err != nil {
			return err
		}
		db.imm = db.imm[1:]
	}

	// Reset WAL since all data is now persisted in SSTables.
	if err := db.wal.Close(); err != nil {
		return err
	}
	walPath := filepath.Join(db.opts.DirPath, "wal")
	if err := os.Remove(walPath); err != nil && !os.IsNotExist(err) {
		return err
	}
	newWal, err := OpenWAL(walPath)
	if err != nil {
		return err
	}
	db.wal = newWal
	return nil
}

func (db *DB) flushMemTable(imm *MemTable) error {
	fileNum := db.manifest.NextFileNum()
	path := filepath.Join(db.opts.DirPath, sstableFileName(fileNum))

	writer, err := sstable.NewWriter(path)
	if err != nil {
		return err
	}

	it := imm.NewIterator()
	it.SeekToFirst()
	var smallest, largest []byte
	for it.Valid() {
		ikey := it.Key()
		value := it.Value()
		if smallest == nil {
			smallest = append([]byte(nil), ikey...)
		}
		largest = append([]byte(nil), ikey...)
		writer.Add(ikey, value)
		it.Next()
	}
	it.Close()
	if err := writer.Finish(); err != nil {
		return err
	}

	fi, err := os.Stat(path)
	if err != nil {
		return err
	}

	edit := &VersionEdit{
		AddedFiles: []FileMetaData{{
			FileNum:  fileNum,
			Level:    0,
			Size:     uint64(fi.Size()),
			Smallest: smallest,
			Largest:  largest,
		}},
	}
	_, err = db.manifest.Apply(edit)
	return err
}

func sstableFileName(fileNum uint64) string {
	return fmt.Sprintf("%06d.sst", fileNum)
}

func keyInRange(userKey []byte, smallest, largest []byte) bool {
	if len(smallest) < 8 || len(largest) < 8 {
		return true
	}
	smUser := utils.InternalKey(smallest).UserKey()
	lgUser := utils.InternalKey(largest).UserKey()
	return bytes.Compare(userKey, smUser) >= 0 && bytes.Compare(userKey, lgUser) <= 0
}
