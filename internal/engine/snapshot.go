package engine

import (
	"sync"
)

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
	if s.db != nil {
		s.db.snapshots.release(s)
		s.db = nil
	}
}

// snapshotList is an ordered list of live snapshots, protected by a mutex.
type snapshotList struct {
	mu   sync.Mutex
	list []*Snapshot
}

// acquire pins a new Snapshot at seqNum.
func (sl *snapshotList) acquire(seqNum uint64, db *DB) *Snapshot {
	sl.mu.Lock()
	defer sl.mu.Unlock()
	s := &Snapshot{seqNum: seqNum, db: db}
	sl.list = append(sl.list, s)
	return s
}

// release removes the snapshot from the list.
func (sl *snapshotList) release(s *Snapshot) {
	sl.mu.Lock()
	defer sl.mu.Unlock()
	for i, snap := range sl.list {
		if snap == s {
			sl.list = append(sl.list[:i], sl.list[i+1:]...)
			return
		}
	}
}

// oldest returns the smallest sequence number among all live snapshots,
// or maxUint64 if there are none.
func (sl *snapshotList) oldest() uint64 {
	sl.mu.Lock()
	defer sl.mu.Unlock()
	if len(sl.list) == 0 {
		return ^uint64(0)
	}
	min := sl.list[0].seqNum
	for _, s := range sl.list[1:] {
		if s.seqNum < min {
			min = s.seqNum
		}
	}
	return min
}
