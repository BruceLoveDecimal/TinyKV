package txn

import "coredb/internal/engine"

// Transaction is an MVCC read-write (or read-only) transaction.
//
// Reads are served from a consistent snapshot at readTs.
// Writes are buffered locally; on Commit they are checked for conflicts,
// assigned a commitTs, and written to the engine atomically.
type Transaction struct {
	db       *engine.DB
	oracle   *Oracle
	readTs   uint64
	readOnly bool

	// pendingWrites holds buffered key→value pairs (value=nil means delete).
	pendingWrites map[string][]byte
	// readSet tracks keys read during the transaction (for conflict detection).
	readSet [][]byte
}

// NewTransaction starts a new read-write transaction.
func NewTransaction(db *engine.DB, oracle *Oracle) *Transaction {
	panic("not implemented")
}

// NewReadOnlyTransaction starts a read-only transaction (no conflict checking).
func NewReadOnlyTransaction(db *engine.DB, oracle *Oracle) *Transaction {
	panic("not implemented")
}

// Get reads the value of key within this transaction's snapshot.
// Pending writes from the same transaction are visible.
func (txn *Transaction) Get(key []byte) ([]byte, error) {
	panic("not implemented")
}

// Put stages a write of key→value in the transaction's write buffer.
func (txn *Transaction) Put(key, value []byte) error {
	panic("not implemented")
}

// Delete stages a tombstone for key.
func (txn *Transaction) Delete(key []byte) error {
	panic("not implemented")
}

// Commit flushes pending writes to the engine.
// Returns ErrConflict if a write-write conflict is detected.
func (txn *Transaction) Commit() error {
	panic("not implemented")
}

// Discard aborts the transaction and releases its resources.
func (txn *Transaction) Discard() {
	panic("not implemented")
}
