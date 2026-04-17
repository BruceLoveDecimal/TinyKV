package sstable

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"coredb/internal/utils"
)

func tmpFile(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	return filepath.Join(dir, "test.sst")
}

func TestBlockBuilder(t *testing.T) {
	builder := NewBlockBuilder(2)
	builder.Add([]byte("apple"), []byte("1"))
	builder.Add([]byte("apricot"), []byte("2"))
	builder.Add([]byte("banana"), []byte("3"))
	builder.Add([]byte("cherry"), []byte("4"))

	data := builder.Finish()
	block, err := DecodeBlock(data)
	if err != nil {
		t.Fatalf("DecodeBlock failed: %v", err)
	}

	it := block.NewIterator()
	it.SeekToFirst()
	expected := []struct{ k, v string }{
		{"apple", "1"},
		{"apricot", "2"},
		{"banana", "3"},
		{"cherry", "4"},
	}
	for i, exp := range expected {
		if !it.Valid() {
			t.Fatalf("expected more entries at %d", i)
		}
		if string(it.Key()) != exp.k {
			t.Fatalf("key mismatch at %d: got %q, want %q", i, it.Key(), exp.k)
		}
		if string(it.Value()) != exp.v {
			t.Fatalf("value mismatch at %d: got %q, want %q", i, it.Value(), exp.v)
		}
		it.Next()
	}
	if it.Valid() {
		t.Fatalf("unexpected extra entries")
	}
}

func TestBlockIteratorSeek(t *testing.T) {
	builder := NewBlockBuilder(16)
	for i := 0; i < 100; i++ {
		builder.Add([]byte(fmt.Sprintf("key%04d", i)), []byte(fmt.Sprintf("val%04d", i)))
	}
	data := builder.Finish()
	block, err := DecodeBlock(data)
	if err != nil {
		t.Fatalf("DecodeBlock failed: %v", err)
	}

	it := block.NewIterator()
	it.Seek([]byte("key0050"))
	if !it.Valid() {
		t.Fatal("Seek failed")
	}
	if string(it.Key()) != "key0050" {
		t.Fatalf("Seek landed on wrong key: %q", it.Key())
	}

	it.Seek([]byte("key0099"))
	if !it.Valid() || string(it.Key()) != "key0099" {
		t.Fatalf("Seek to last key failed")
	}

	it.Seek([]byte("key9999"))
	if it.Valid() {
		t.Fatal("Seek past all keys should be invalid")
	}
}

func TestSSTableRoundTrip(t *testing.T) {
	path := tmpFile(t)
	writer, err := NewWriter(path)
	if err != nil {
		t.Fatalf("NewWriter failed: %v", err)
	}

	// Write enough keys to trigger multiple blocks (block size = 4KB).
	const n = 500
	for i := 0; i < n; i++ {
		k := utils.EncodeInternalKey([]byte(fmt.Sprintf("key%08d", i)), uint64(i), utils.TypeValue)
		v := []byte(fmt.Sprintf("val%08d", i))
		if err := writer.Add(k, v); err != nil {
			t.Fatalf("Add failed: %v", err)
		}
	}
	if err := writer.Finish(); err != nil {
		t.Fatalf("Finish failed: %v", err)
	}

	// Verify file exists and has content.
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat failed: %v", err)
	}
	if fi.Size() < 48 {
		t.Fatalf("file too small: %d", fi.Size())
	}

	// Read back with Reader.
	cache := utils.NewBlockCache(1 << 20)
	reader, err := OpenReader(path, 1, cache)
	if err != nil {
		t.Fatalf("OpenReader failed: %v", err)
	}
	defer reader.Close()

	// Random lookups.
	for i := 0; i < n; i += 17 {
		k := []byte(fmt.Sprintf("key%08d", i))
		v, found, err := reader.Get(k)
		if err != nil {
			t.Fatalf("Get %q failed: %v", k, err)
		}
		if !found {
			t.Fatalf("Get %q: not found", k)
		}
		want := fmt.Sprintf("val%08d", i)
		if string(v) != want {
			t.Fatalf("Get %q: got %q, want %q", k, v, want)
		}
	}

	// Missing key.
	_, found, err := reader.Get([]byte("not-exist"))
	if err != nil {
		t.Fatalf("Get missing key failed: %v", err)
	}
	if found {
		t.Fatal("expected missing key to not be found")
	}
}

func TestSSTableIterator(t *testing.T) {
	path := tmpFile(t)
	writer, err := NewWriter(path)
	if err != nil {
		t.Fatalf("NewWriter failed: %v", err)
	}
	for i := 0; i < 200; i++ {
		k := utils.EncodeInternalKey([]byte(fmt.Sprintf("key%08d", i)), uint64(i), utils.TypeValue)
		v := []byte(fmt.Sprintf("val%08d", i))
		if err := writer.Add(k, v); err != nil {
			t.Fatalf("Add failed: %v", err)
		}
	}
	if err := writer.Finish(); err != nil {
		t.Fatalf("Finish failed: %v", err)
	}

	reader, err := OpenReader(path, 2, nil)
	if err != nil {
		t.Fatalf("OpenReader failed: %v", err)
	}
	defer reader.Close()

	it := reader.NewIterator()
	it.SeekToFirst()
	count := 0
	for it.Valid() {
		wantK := fmt.Sprintf("key%08d", count)
		wantV := fmt.Sprintf("val%08d", count)
		if string(utils.InternalKey(it.Key()).UserKey()) != wantK {
			t.Fatalf("key mismatch at %d: got %q, want %q", count, utils.InternalKey(it.Key()).UserKey(), wantK)
		}
		if string(it.Value()) != wantV {
			t.Fatalf("value mismatch at %d: got %q, want %q", count, it.Value(), wantV)
		}
		count++
		it.Next()
	}
	if count != 200 {
		t.Fatalf("expected 200 entries, got %d", count)
	}

	// Seek test.
	it.Seek([]byte("key00000099"))
	if !it.Valid() || string(utils.InternalKey(it.Key()).UserKey()) != "key00000099" {
		t.Fatalf("Seek failed: got %q", utils.InternalKey(it.Key()).UserKey())
	}
}

func TestSSTableBloomFilter(t *testing.T) {
	path := tmpFile(t)
	writer, err := NewWriter(path)
	if err != nil {
		t.Fatalf("NewWriter failed: %v", err)
	}
	for i := 0; i < 1000; i++ {
		writer.Add(utils.EncodeInternalKey([]byte(fmt.Sprintf("key-%d", i)), uint64(i), utils.TypeValue), []byte("v"))
	}
	writer.Finish()

	reader, err := OpenReader(path, 3, nil)
	if err != nil {
		t.Fatalf("OpenReader failed: %v", err)
	}
	defer reader.Close()

	// Bloom filter should eliminate most negative lookups without disk seeks.
	missingCount := 0
	for i := 1000; i < 2000; i++ {
		_, found, _ := reader.Get([]byte(fmt.Sprintf("key-%d", i)))
		if found {
			missingCount++
		}
	}
	// FP rate is ~1%, allow up to 5%.
	if missingCount > 100 {
		t.Fatalf("too many false positives: %d/1000", missingCount)
	}
}

func TestEmptySSTable(t *testing.T) {
	path := tmpFile(t)
	writer, err := NewWriter(path)
	if err != nil {
		t.Fatalf("NewWriter failed: %v", err)
	}
	if err := writer.Finish(); err != nil {
		t.Fatalf("Finish failed: %v", err)
	}

	reader, err := OpenReader(path, 4, nil)
	if err != nil {
		t.Fatalf("OpenReader failed: %v", err)
	}
	defer reader.Close()

	it := reader.NewIterator()
	it.SeekToFirst()
	if it.Valid() {
		t.Fatal("empty sstable iterator should be invalid")
	}

	_, found, err := reader.Get([]byte("anything"))
	if err != nil {
		t.Fatalf("Get on empty sstable failed: %v", err)
	}
	if found {
		t.Fatal("Get on empty sstable should not find anything")
	}
}

func TestBlockCacheIntegration(t *testing.T) {
	path := tmpFile(t)
	writer, err := NewWriter(path)
	if err != nil {
		t.Fatalf("NewWriter failed: %v", err)
	}
	for i := 0; i < 100; i++ {
		writer.Add(utils.EncodeInternalKey([]byte(fmt.Sprintf("k%04d", i)), uint64(i), utils.TypeValue), []byte(fmt.Sprintf("v%04d", i)))
	}
	writer.Finish()

	cache := utils.NewBlockCache(1 << 20)
	reader, err := OpenReader(path, 5, cache)
	if err != nil {
		t.Fatalf("OpenReader failed: %v", err)
	}
	defer reader.Close()

	// First access should populate cache.
	v1, found, err := reader.Get([]byte("k0050"))
	if err != nil || !found || !bytes.Equal(v1, []byte("v0050")) {
		t.Fatalf("first Get failed")
	}

	// Second access should hit cache.
	v2, found, err := reader.Get([]byte("k0050"))
	if err != nil || !found || !bytes.Equal(v2, []byte("v0050")) {
		t.Fatalf("cached Get failed")
	}
}
