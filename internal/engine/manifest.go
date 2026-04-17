package engine

import (
	"encoding/binary"
	"errors"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"sync/atomic"

	"coredb/internal/utils"
)

// FileMetaData describes a single SSTable file in the version.
type FileMetaData struct {
	FileNum  uint64
	Level    int
	Size     uint64
	Smallest []byte // smallest InternalKey
	Largest  []byte // largest InternalKey
}

// Version is an immutable snapshot of the set of SSTable files across all levels.
// It is reference-counted: compaction creates a new Version and releases the old one.
type Version struct {
	files [maxLevels][]FileMetaData
	refs  int32
}

const maxLevels = 7

// Ref increments the reference count.
func (v *Version) Ref() {
	atomic.AddInt32(&v.refs, 1)
}

// Unref decrements the reference count.
func (v *Version) Unref() {
	atomic.AddInt32(&v.refs, -1)
}

// NumFiles returns the number of files in the given level.
func (v *Version) NumFiles(level int) int {
	if level < 0 || level >= maxLevels {
		return 0
	}
	return len(v.files[level])
}

// Files returns a copy of the file list for the given level.
func (v *Version) Files(level int) []FileMetaData {
	if level < 0 || level >= maxLevels {
		return nil
	}
	out := make([]FileMetaData, len(v.files[level]))
	copy(out, v.files[level])
	return out
}

func (v *Version) copy() *Version {
	nv := &Version{refs: 1}
	for i := 0; i < maxLevels; i++ {
		nv.files[i] = make([]FileMetaData, len(v.files[i]))
		copy(nv.files[i], v.files[i])
	}
	return nv
}

func (v *Version) addFile(f FileMetaData) {
	v.files[f.Level] = append(v.files[f.Level], f)
	sort.Slice(v.files[f.Level], func(i, j int) bool {
		return utils.CompareInternalKeys(v.files[f.Level][i].Smallest, v.files[f.Level][j].Smallest) < 0
	})
}

func (v *Version) removeFile(level int, fileNum uint64) {
	files := v.files[level]
	for i, f := range files {
		if f.FileNum == fileNum {
			v.files[level] = append(files[:i], files[i+1:]...)
			return
		}
	}
}

// VersionEdit records a delta between two consecutive Versions
// (files added / deleted by a flush or compaction).
type VersionEdit struct {
	AddedFiles   []FileMetaData
	DeletedFiles []FileMetaData // identified by (level, fileNum)
}

// Manifest persists VersionEdits to disk so the current Version can be
// reconstructed after a crash.
type Manifest struct {
	mu          sync.Mutex
	dir         string
	file        *os.File
	current     *Version
	nextFileNum uint64
}

// OpenManifest loads or creates a Manifest at the given directory.
func OpenManifest(dir string) (*Manifest, error) {
	path := filepath.Join(dir, "MANIFEST")
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0644)
	if err != nil {
		return nil, err
	}
	m := &Manifest{
		dir:         dir,
		file:        f,
		current:     &Version{},
		nextFileNum: 1,
	}
	if err := m.replay(); err != nil {
		f.Close()
		return nil, err
	}
	return m, nil
}

// Apply atomically applies a VersionEdit and writes it to the manifest log.
func (m *Manifest) Apply(edit *VersionEdit) (*Version, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	payload := encodeVersionEdit(edit)
	record := make([]byte, 8+len(payload))
	binary.LittleEndian.PutUint32(record[0:], crc32.ChecksumIEEE(payload))
	binary.LittleEndian.PutUint32(record[4:], uint32(len(payload)))
	copy(record[8:], payload)

	if _, err := m.file.Write(record); err != nil {
		return nil, err
	}
	if err := m.file.Sync(); err != nil {
		return nil, err
	}

	m.applyEdit(edit)
	m.current.Ref()
	return m.current, nil
}

// Current returns the current Version.
func (m *Manifest) Current() *Version {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.current.Ref()
	return m.current
}

// NextFileNum returns a new unique file number.
func (m *Manifest) NextFileNum() uint64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := m.nextFileNum
	m.nextFileNum++
	return n
}

// Close flushes and closes the manifest file.
func (m *Manifest) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.file != nil {
		return m.file.Close()
	}
	return nil
}

func (m *Manifest) replay() error {
	data, err := io.ReadAll(m.file)
	if err != nil {
		return err
	}
	if len(data) == 0 {
		return nil
	}
	offset := 0
	for offset < len(data) {
		if offset+8 > len(data) {
			return errors.New("truncated manifest record")
		}
		length := binary.LittleEndian.Uint32(data[offset+4 : offset+8])
		if offset+8+int(length) > len(data) {
			return errors.New("truncated manifest record payload")
		}
		payload := data[offset+8 : offset+8+int(length)]
		edit, err := decodeVersionEdit(payload)
		if err != nil {
			return err
		}
		m.applyEdit(edit)
		offset += 8 + int(length)
	}
	return nil
}

func (m *Manifest) applyEdit(edit *VersionEdit) {
	newVersion := m.current.copy()
	for _, f := range edit.DeletedFiles {
		newVersion.removeFile(f.Level, f.FileNum)
	}
	for _, f := range edit.AddedFiles {
		newVersion.addFile(f)
		if f.FileNum >= m.nextFileNum {
			m.nextFileNum = f.FileNum + 1
		}
	}
	m.current = newVersion
}

func encodeVersionEdit(edit *VersionEdit) []byte {
	var buf []byte
	buf = utils.PutVarint(buf, uint64(len(edit.AddedFiles)))
	for _, f := range edit.AddedFiles {
		buf = utils.PutVarint(buf, uint64(f.Level))
		buf = utils.PutVarint(buf, f.FileNum)
		buf = utils.PutVarint(buf, f.Size)
		buf = utils.PutVarint(buf, uint64(len(f.Smallest)))
		buf = append(buf, f.Smallest...)
		buf = utils.PutVarint(buf, uint64(len(f.Largest)))
		buf = append(buf, f.Largest...)
	}
	buf = utils.PutVarint(buf, uint64(len(edit.DeletedFiles)))
	for _, f := range edit.DeletedFiles {
		buf = utils.PutVarint(buf, uint64(f.Level))
		buf = utils.PutVarint(buf, f.FileNum)
	}
	return buf
}

func decodeVersionEdit(data []byte) (*VersionEdit, error) {
	edit := &VersionEdit{}
	offset := 0
	if offset >= len(data) {
		return edit, nil
	}
	nAdded, n := utils.DecodeVarint(data[offset:])
	offset += n
	for i := uint64(0); i < nAdded; i++ {
		level, n := utils.DecodeVarint(data[offset:])
		offset += n
		fileNum, n := utils.DecodeVarint(data[offset:])
		offset += n
		size, n := utils.DecodeVarint(data[offset:])
		offset += n
		smLen, n := utils.DecodeVarint(data[offset:])
		offset += n
		if offset+int(smLen) > len(data) {
			return nil, errors.New("corrupted version edit: smallest key truncated")
		}
		smallest := append([]byte(nil), data[offset:offset+int(smLen)]...)
		offset += int(smLen)
		if offset >= len(data) {
			return nil, errors.New("corrupted version edit: missing largest key length")
		}
		lgLen, n := utils.DecodeVarint(data[offset:])
		offset += n
		if offset+int(lgLen) > len(data) {
			return nil, errors.New("corrupted version edit: largest key truncated")
		}
		largest := append([]byte(nil), data[offset:offset+int(lgLen)]...)
		offset += int(lgLen)
		edit.AddedFiles = append(edit.AddedFiles, FileMetaData{
			Level:    int(level),
			FileNum:  fileNum,
			Size:     size,
			Smallest: smallest,
			Largest:  largest,
		})
	}
	if offset >= len(data) {
		return edit, nil
	}
	if offset >= len(data) {
		return edit, nil
	}
	nDeleted, n := utils.DecodeVarint(data[offset:])
	offset += n
	for i := uint64(0); i < nDeleted; i++ {
		if offset >= len(data) {
			return nil, errors.New("corrupted version edit: deleted file truncated")
		}
		level, n := utils.DecodeVarint(data[offset:])
		offset += n
		if offset >= len(data) {
			return nil, errors.New("corrupted version edit: deleted file truncated")
		}
		fileNum, n := utils.DecodeVarint(data[offset:])
		offset += n
		edit.DeletedFiles = append(edit.DeletedFiles, FileMetaData{
			Level:   int(level),
			FileNum: fileNum,
		})
	}
	return edit, nil
}
