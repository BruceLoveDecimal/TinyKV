package engine

import "time"

// CompactionOptions controls leveled compaction behaviour.
type CompactionOptions struct {
	// L0 triggers a compaction when it reaches this many files.
	L0CompactionTrigger int
	// LevelMultiplier is the size ratio between consecutive levels (default 10).
	LevelMultiplier int
	// BaseLevelSize is the target size for L1 in bytes.
	BaseLevelSize int64
	// TTL is the maximum age of a key-value pair; zero means no TTL.
	TTL time.Duration
}

// Compactor runs leveled compaction in the background.
// It picks the most beneficial input files, merges them, and installs a
// new Version via the Manifest.
type Compactor struct {
	db   *DB
	opts CompactionOptions
}

// NewCompactor creates a Compactor for the given DB.
func NewCompactor(db *DB, opts CompactionOptions) *Compactor {
	panic("not implemented")
}

// Run starts the background compaction loop. Call Stop to terminate it.
func (c *Compactor) Run() {
	panic("not implemented")
}

// Stop signals the compaction loop to exit and waits for it to finish.
func (c *Compactor) Stop() {
	panic("not implemented")
}

// pickCompaction selects the level and file set for the next compaction.
func (c *Compactor) pickCompaction(v *Version) *compactionJob {
	panic("not implemented")
}

// compactionJob holds the inputs and outputs for one compaction run.
type compactionJob struct {
	level   int
	inputs  [2][]FileMetaData // inputs[0]=level, inputs[1]=level+1
	outputs []FileMetaData
}

// run executes the merge, writing new SSTable files and updating the Manifest.
func (j *compactionJob) run(db *DB) error {
	panic("not implemented")
}

// shouldDrop returns true if the key should be dropped by the TTL filter.
func shouldDrop(key []byte, seqNum uint64, ttl time.Duration) bool {
	panic("not implemented")
}
