package engine

import "sync"

// Snapshot represents an immutable read view at a fixed sequence number.
// Multiple readers can hold Snapshots concurrently; compaction will not
// discard any key versions that are still visible to a live Snapshot.
type Snapshot struct {
	seqNum uint64
	db     *DB
}

// SeqNum returns the sequence number this snapshot is pinned at.
func (s *Snapshot) SeqNum() uint64 { return s.seqNum }

// Release returns the Snapshot to the DB, allowing compaction to proceed.
func (s *Snapshot) Release() {
	panic("not implemented")
}

// snapshotList is an ordered list of live snapshots, protected by a mutex.
type snapshotList struct {
	mu   sync.Mutex
	list []*Snapshot
}

// acquire pins a new Snapshot at seqNum.
func (sl *snapshotList) acquire(seqNum uint64, db *DB) *Snapshot {
	panic("not implemented")
}

// release removes the snapshot from the list.
func (sl *snapshotList) release(s *Snapshot) {
	panic("not implemented")
}

// oldest returns the smallest sequence number among all live snapshots,
// or maxUint64 if there are none.
func (sl *snapshotList) oldest() uint64 {
	panic("not implemented")
}
