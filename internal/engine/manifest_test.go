package engine

import (
	"os"
	"path/filepath"
	"testing"

	"coredb/internal/utils"
)

func TestManifestBasic(t *testing.T) {
	dir := t.TempDir()
	m, err := OpenManifest(dir)
	if err != nil {
		t.Fatalf("OpenManifest failed: %v", err)
	}
	defer m.Close()

	v := m.Current()
	if v.NumFiles(0) != 0 {
		t.Fatalf("expected empty version")
	}
	v.Unref()
}

func TestManifestApplyAndReplay(t *testing.T) {
	dir := t.TempDir()
	m, err := OpenManifest(dir)
	if err != nil {
		t.Fatalf("OpenManifest failed: %v", err)
	}

	edit := &VersionEdit{
		AddedFiles: []FileMetaData{
			{FileNum: 1, Level: 0, Size: 100, Smallest: []byte("a"), Largest: []byte("b")},
			{FileNum: 2, Level: 0, Size: 200, Smallest: []byte("c"), Largest: []byte("d")},
		},
	}
	v, err := m.Apply(edit)
	if err != nil {
		t.Fatalf("Apply failed: %v", err)
	}
	if v.NumFiles(0) != 2 {
		t.Fatalf("expected 2 files in L0, got %d", v.NumFiles(0))
	}
	v.Unref()
	m.Close()

	// Reopen and verify replay.
	m2, err := OpenManifest(dir)
	if err != nil {
		t.Fatalf("OpenManifest replay failed: %v", err)
	}
	defer m2.Close()

	v2 := m2.Current()
	if v2.NumFiles(0) != 2 {
		t.Fatalf("expected 2 files after replay, got %d", v2.NumFiles(0))
	}
	files := v2.Files(0)
	if files[0].FileNum != 1 || files[1].FileNum != 2 {
		t.Fatalf("file numbers mismatch after replay")
	}
	v2.Unref()
}

func TestManifestDeleteFile(t *testing.T) {
	dir := t.TempDir()
	m, err := OpenManifest(dir)
	if err != nil {
		t.Fatalf("OpenManifest failed: %v", err)
	}
	defer m.Close()

	m.Apply(&VersionEdit{
		AddedFiles: []FileMetaData{
			{FileNum: 1, Level: 0, Size: 100},
			{FileNum: 2, Level: 0, Size: 200},
		},
	})
	m.Apply(&VersionEdit{
		DeletedFiles: []FileMetaData{{FileNum: 1, Level: 0}},
	})

	v := m.Current()
	if v.NumFiles(0) != 1 {
		t.Fatalf("expected 1 file after delete, got %d", v.NumFiles(0))
	}
	if v.Files(0)[0].FileNum != 2 {
		t.Fatal("wrong file remaining after delete")
	}
	v.Unref()
}

func TestManifestNextFileNum(t *testing.T) {
	dir := t.TempDir()
	m, err := OpenManifest(dir)
	if err != nil {
		t.Fatalf("OpenManifest failed: %v", err)
	}
	defer m.Close()

	n1 := m.NextFileNum()
	n2 := m.NextFileNum()
	if n2 != n1+1 {
		t.Fatalf("expected sequential file numbers: %d, %d", n1, n2)
	}

	m.Apply(&VersionEdit{
		AddedFiles: []FileMetaData{{FileNum: 10, Level: 0, Size: 1}},
	})

	// After adding file 10, next should be at least 11.
	n3 := m.NextFileNum()
	if n3 < 11 {
		t.Fatalf("expected next file num >= 11, got %d", n3)
	}
}

func TestManifestSortedFiles(t *testing.T) {
	dir := t.TempDir()
	m, err := OpenManifest(dir)
	if err != nil {
		t.Fatalf("OpenManifest failed: %v", err)
	}
	defer m.Close()

	// Add files out of order.
	m.Apply(&VersionEdit{
		AddedFiles: []FileMetaData{
			{FileNum: 1, Level: 1, Size: 100, Smallest: utils.EncodeInternalKey([]byte("z"), 1, utils.TypeValue), Largest: utils.EncodeInternalKey([]byte("z"), 1, utils.TypeValue)},
			{FileNum: 2, Level: 1, Size: 100, Smallest: utils.EncodeInternalKey([]byte("a"), 1, utils.TypeValue), Largest: utils.EncodeInternalKey([]byte("a"), 1, utils.TypeValue)},
			{FileNum: 3, Level: 1, Size: 100, Smallest: utils.EncodeInternalKey([]byte("m"), 1, utils.TypeValue), Largest: utils.EncodeInternalKey([]byte("m"), 1, utils.TypeValue)},
		},
	})

	v := m.Current()
	files := v.Files(1)
	if len(files) != 3 {
		t.Fatalf("expected 3 files, got %d", len(files))
	}
	// Should be sorted by Smallest key.
	for i := 1; i < len(files); i++ {
		if utils.CompareInternalKeys(files[i-1].Smallest, files[i].Smallest) >= 0 {
			t.Fatal("files not sorted by smallest key")
		}
	}
	v.Unref()
}

func TestManifestMultipleEdits(t *testing.T) {
	dir := t.TempDir()
	m, err := OpenManifest(dir)
	if err != nil {
		t.Fatalf("OpenManifest failed: %v", err)
	}
	m.Close()

	// Simulate multiple flushes/compactions.
	m, _ = OpenManifest(dir)
	for i := uint64(1); i <= 5; i++ {
		_, err := m.Apply(&VersionEdit{
			AddedFiles: []FileMetaData{
				{FileNum: i, Level: 0, Size: i * 100},
			},
		})
		if err != nil {
			t.Fatalf("Apply edit %d failed: %v", i, err)
		}
	}
	m.Close()

	// Reopen and verify.
	m, _ = OpenManifest(dir)
	defer m.Close()
	v := m.Current()
	if v.NumFiles(0) != 5 {
		t.Fatalf("expected 5 files after replay, got %d", v.NumFiles(0))
	}
	v.Unref()
}

func TestManifestCorruptedRecord(t *testing.T) {
	dir := t.TempDir()
	m, err := OpenManifest(dir)
	if err != nil {
		t.Fatalf("OpenManifest failed: %v", err)
	}
	m.Close()

	// Corrupt the manifest file by appending garbage.
	path := filepath.Join(dir, "MANIFEST")
	f, err := openFileAppend(path)
	if err != nil {
		t.Fatalf("open manifest failed: %v", err)
	}
	f.Write([]byte{0xFF, 0xFF, 0xFF, 0xFF, 0x05, 0x00, 0x00, 0x00, 0x01, 0x02, 0x03, 0x04, 0x05})
	f.Close()

	// Reopen should fail because of bad CRC/truncated record.
	_, err = OpenManifest(dir)
	if err == nil {
		t.Fatal("expected error on corrupted manifest")
	}
}

func openFileAppend(path string) (*os.File, error) {
	return os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0644)
}
