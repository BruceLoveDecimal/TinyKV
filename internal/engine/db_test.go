package engine

import (
	"bytes"
	"fmt"
	"sync"
	"testing"

	"coredb/internal/utils"
)

func TestDBBasicCRUD(t *testing.T) {
	dir := t.TempDir()
	db, err := Open(Options{DirPath: dir, MemTableSize: 1 << 20})
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}

	// Put
	if err := db.Put([]byte("hello"), []byte("world")); err != nil {
		t.Fatalf("Put failed: %v", err)
	}

	// Get
	val, err := db.Get([]byte("hello"))
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if !bytes.Equal(val, []byte("world")) {
		t.Fatalf("value mismatch: got %q", val)
	}

	// Overwrite
	if err := db.Put([]byte("hello"), []byte("world2")); err != nil {
		t.Fatalf("Put overwrite failed: %v", err)
	}
	val, err = db.Get([]byte("hello"))
	if err != nil {
		t.Fatalf("Get after overwrite failed: %v", err)
	}
	if !bytes.Equal(val, []byte("world2")) {
		t.Fatalf("value mismatch after overwrite: got %q", val)
	}

	// Delete
	if err := db.Delete([]byte("hello")); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	_, err = db.Get([]byte("hello"))
	if err != ErrKeyNotFound {
		t.Fatalf("expected ErrKeyNotFound after delete, got %v", err)
	}

	// Missing key
	_, err = db.Get([]byte("notexist"))
	if err != ErrKeyNotFound {
		t.Fatalf("expected ErrKeyNotFound, got %v", err)
	}

	if err := db.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}
}

func TestDBRecoverFromWAL(t *testing.T) {
	dir := t.TempDir()

	// Phase 1: write some data and close.
	db, err := Open(Options{DirPath: dir, MemTableSize: 1 << 20})
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	for i := 0; i < 100; i++ {
		k := []byte(fmt.Sprintf("key%04d", i))
		v := []byte(fmt.Sprintf("val%04d", i))
		if err := db.Put(k, v); err != nil {
			t.Fatalf("Put failed: %v", err)
		}
	}
	if err := db.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	// Phase 2: reopen and verify WAL replay.
	db2, err := Open(Options{DirPath: dir, MemTableSize: 1 << 20})
	if err != nil {
		t.Fatalf("Reopen failed: %v", err)
	}
	defer db2.Close()

	for i := 0; i < 100; i++ {
		k := []byte(fmt.Sprintf("key%04d", i))
		want := []byte(fmt.Sprintf("val%04d", i))
		got, err := db2.Get(k)
		if err != nil {
			t.Fatalf("Get %q after replay failed: %v", k, err)
		}
		if !bytes.Equal(got, want) {
			t.Fatalf("value mismatch for %q: got %q, want %q", k, got, want)
		}
	}
}

func TestDBFlushAndRecover(t *testing.T) {
	dir := t.TempDir()

	// Use a small memtable size to force flush.
	db, err := Open(Options{DirPath: dir, MemTableSize: 512})
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}

	// Write enough data to trigger at least one flush.
	for i := 0; i < 200; i++ {
		k := []byte(fmt.Sprintf("key%08d", i))
		v := []byte(fmt.Sprintf("val%08d", i))
		if err := db.Put(k, v); err != nil {
			t.Fatalf("Put failed: %v", err)
		}
	}
	if err := db.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	// Reopen and verify data is still readable (from SSTables + WAL).
	db2, err := Open(Options{DirPath: dir, MemTableSize: 512})
	if err != nil {
		t.Fatalf("Reopen failed: %v", err)
	}
	defer db2.Close()

	for i := 0; i < 200; i++ {
		k := []byte(fmt.Sprintf("key%08d", i))
		want := []byte(fmt.Sprintf("val%08d", i))
		got, err := db2.Get(k)
		if err != nil {
			t.Fatalf("Get %q after flush+reopen failed: %v", k, err)
		}
		if !bytes.Equal(got, want) {
			t.Fatalf("value mismatch for %q: got %q, want %q", k, got, want)
		}
	}
}

func TestDBIterator(t *testing.T) {
	dir := t.TempDir()
	db, err := Open(Options{DirPath: dir, MemTableSize: 1 << 20})
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer db.Close()

	for i := 0; i < 50; i++ {
		db.Put([]byte(fmt.Sprintf("key%04d", i)), []byte(fmt.Sprintf("val%04d", i)))
	}

	it := db.NewIterator()
	defer it.Close()
	it.SeekToFirst()

	count := 0
	for it.Valid() {
		wantK := fmt.Sprintf("key%04d", count)
		wantV := fmt.Sprintf("val%04d", count)
		if string(utils.InternalKey(it.Key()).UserKey()) != wantK {
			t.Fatalf("key mismatch at %d: got %q, want %q", count, utils.InternalKey(it.Key()).UserKey(), wantK)
		}
		if string(it.Value()) != wantV {
			t.Fatalf("value mismatch at %d: got %q, want %q", count, it.Value(), wantV)
		}
		count++
		it.Next()
	}
	if count != 50 {
		t.Fatalf("expected 50 entries, got %d", count)
	}
}

func TestDBConcurrentPuts(t *testing.T) {
	dir := t.TempDir()
	db, err := Open(Options{DirPath: dir, MemTableSize: 1 << 20})
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer db.Close()

	const (
		goroutines = 8
		perG       = 100
	)
	var wg sync.WaitGroup
	for g := 0; g < goroutines; g++ {
		g := g
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < perG; i++ {
				k := []byte(fmt.Sprintf("g%02d-key%04d", g, i))
				v := []byte(fmt.Sprintf("g%02d-val%04d", g, i))
				if err := db.Put(k, v); err != nil {
					t.Errorf("Put failed: %v", err)
				}
			}
		}()
	}
	wg.Wait()

	for g := 0; g < goroutines; g++ {
		for i := 0; i < perG; i++ {
			k := []byte(fmt.Sprintf("g%02d-key%04d", g, i))
			want := []byte(fmt.Sprintf("g%02d-val%04d", g, i))
			got, err := db.Get(k)
			if err != nil {
				t.Errorf("Get %q failed: %v", k, err)
				continue
			}
			if !bytes.Equal(got, want) {
				t.Errorf("value mismatch for %q", k)
			}
		}
	}
}
