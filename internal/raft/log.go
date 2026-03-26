package raft

// Entry is a single record in the Raft log.
type Entry struct {
	Index uint64
	Term  uint64
	Data  []byte
}

// RaftLog stores the in-memory and on-disk portions of the Raft log.
// Entries before a snapshot are truncated; entries after are kept in memory
// and durably persisted via the engine.
type RaftLog struct {
	// TODO: stable log (persisted), unstable log (buffered), snapshot metadata
}

// NewRaftLog creates a RaftLog, loading persisted entries from storage.
func NewRaftLog() *RaftLog {
	panic("not implemented")
}

// Append adds entries to the unstable log.
func (l *RaftLog) Append(entries []Entry) {
	panic("not implemented")
}

// Entries returns log entries in the range [lo, hi).
func (l *RaftLog) Entries(lo, hi uint64) ([]Entry, error) {
	panic("not implemented")
}

// LastIndex returns the index of the last entry in the log.
func (l *RaftLog) LastIndex() uint64 {
	panic("not implemented")
}

// Term returns the term of the entry at index, or 0 if not found.
func (l *RaftLog) Term(index uint64) (uint64, error) {
	panic("not implemented")
}

// Commit advances the committed index to min(committed, LastIndex).
func (l *RaftLog) Commit(committed uint64) {
	panic("not implemented")
}
