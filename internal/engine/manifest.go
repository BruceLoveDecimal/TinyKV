package engine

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

// VersionEdit records a delta between two consecutive Versions
// (files added / deleted by a flush or compaction).
type VersionEdit struct {
	AddedFiles   []FileMetaData
	DeletedFiles []FileMetaData // identified by (level, fileNum)
	// TODO: comparator name, log number, next file number, last sequence
}

// Manifest persists VersionEdits to disk so the current Version can be
// reconstructed after a crash.
type Manifest struct {
	// TODO: current version, edit log file, next file number
}

// OpenManifest loads or creates a Manifest at the given directory.
func OpenManifest(dir string) (*Manifest, error) {
	panic("not implemented")
}

// Apply atomically applies a VersionEdit and writes it to the manifest log.
func (m *Manifest) Apply(edit *VersionEdit) (*Version, error) {
	panic("not implemented")
}

// Current returns the current Version.
func (m *Manifest) Current() *Version {
	panic("not implemented")
}

// Close flushes and closes the manifest file.
func (m *Manifest) Close() error {
	panic("not implemented")
}
