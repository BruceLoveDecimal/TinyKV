// Package txn implements MVCC transactions on top of the storage engine.
package txn

import "sync/atomic"

// Oracle assigns monotonically increasing commit timestamps and tracks
// which transactions are currently in-flight.
type Oracle struct {
	nextTs uint64 // accessed via atomic
	// TODO: pending commit tracking for read-your-writes consistency
}

// NewOracle creates an Oracle starting at the given timestamp.
func NewOracle(startTs uint64) *Oracle {
	return &Oracle{nextTs: startTs}
}

// ReadTs returns a timestamp suitable for starting a read-only transaction.
// It is equal to the latest committed timestamp.
func (o *Oracle) ReadTs() uint64 {
	panic("not implemented")
}

// NewCommitTs reserves and returns a new commit timestamp for a
// read-write transaction. Returns an error if the transaction has a
// write-write conflict.
func (o *Oracle) NewCommitTs(txn *Transaction) (uint64, error) {
	panic("not implemented")
}

// doneCommit is called when a transaction finishes committing (success or fail).
func (o *Oracle) doneCommit(commitTs uint64) {
	_ = atomic.LoadUint64(&o.nextTs) // silence unused import
	panic("not implemented")
}
