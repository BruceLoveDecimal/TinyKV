package engine

import (
	"encoding/binary"
	"errors"
	"hash/crc32"
	"io"
	"os"
)

// WAL (Write-Ahead Log) persists every write before it is applied to the
// MemTable. On restart, the WAL is replayed to reconstruct any unflushed data.
//
// Record format (per entry):
//   checksum (4B) | length (4B) | type (1B) | payload
type WAL struct {
	file *os.File
}

// OpenWAL opens or creates a WAL file at the given path.
func OpenWAL(path string) (*WAL, error) {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0644)
	if err != nil {
		return nil, err
	}
	return &WAL{file: f}, nil
}

// Write appends an encoded record to the WAL.
func (w *WAL) Write(record []byte) error {
	buf := make([]byte, 9+len(record))
	binary.LittleEndian.PutUint32(buf[4:], uint32(len(record)))
	buf[8] = 0 // type = full record
	copy(buf[9:], record)
	binary.LittleEndian.PutUint32(buf[0:], crc32.ChecksumIEEE(buf[4:]))
	if _, err := w.file.Write(buf); err != nil {
		return err
	}
	return nil
}

// Sync flushes the WAL to disk.
func (w *WAL) Sync() error {
	return w.file.Sync()
}

// Close closes the underlying file.
func (w *WAL) Close() error {
	if w.file != nil {
		return w.file.Close()
	}
	return nil
}

// Replay reads all records from the WAL and calls fn for each one.
// Used during DB recovery.
func (w *WAL) Replay(fn func(record []byte) error) error {
	if _, err := w.file.Seek(0, io.SeekStart); err != nil {
		return err
	}
	for {
		var header [9]byte
		if _, err := io.ReadFull(w.file, header[:]); err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}
		checksum := binary.LittleEndian.Uint32(header[0:4])
		length := binary.LittleEndian.Uint32(header[4:8])
		_ = header[8] // record type

		payload := make([]byte, length)
		if _, err := io.ReadFull(w.file, payload); err != nil {
			return err
		}

		computed := crc32.ChecksumIEEE(header[4:])
		computed = crc32.Update(computed, crc32.IEEETable, payload)
		if computed != checksum {
			return errors.New("wal checksum mismatch")
		}
		if err := fn(append([]byte(nil), payload...)); err != nil {
			return err
		}
	}
}
