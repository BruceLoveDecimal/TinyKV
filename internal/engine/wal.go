package engine

import "os"

// WAL (Write-Ahead Log) persists every write before it is applied to the
// MemTable. On restart, the WAL is replayed to reconstruct any unflushed data.
//
// Record format (per entry):
//   checksum (4B) | length (4B) | type (1B) | payload
type WAL struct {
	file   *os.File
	offset int64
}

// OpenWAL opens or creates a WAL file at the given path.
func OpenWAL(path string) (*WAL, error) {
	panic("not implemented")
}

// Write appends an encoded record to the WAL and syncs if required.
func (w *WAL) Write(record []byte) error {
	panic("not implemented")
}

// Sync flushes the WAL to disk.
func (w *WAL) Sync() error {
	panic("not implemented")
}

// Close closes the underlying file.
func (w *WAL) Close() error {
	panic("not implemented")
}

// Replay reads all records from the WAL and calls fn for each one.
// Used during DB recovery.
func (w *WAL) Replay(fn func(record []byte) error) error {
	panic("not implemented")
}
