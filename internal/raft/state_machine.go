package raft

// StateMachine is the interface between the Raft log and the storage engine.
// The Raft node calls Apply for every committed entry in order.
type StateMachine interface {
	// Apply executes a committed log entry against the state machine.
	Apply(entry Entry) error

	// Snapshot produces a serialised point-in-time snapshot of the state.
	Snapshot() ([]byte, error)

	// Restore replaces the current state with a previously taken snapshot.
	Restore(snapshot []byte) error
}

// EngineSM adapts engine.DB to the StateMachine interface.
type EngineSM struct {
	// TODO: embed *engine.DB, decode entry.Data into Put/Delete/Txn ops
}

// NewEngineSM creates an EngineSM wrapping the given DB.
func NewEngineSM( /* db *engine.DB */ ) *EngineSM {
	panic("not implemented")
}

func (sm *EngineSM) Apply(entry Entry) error  { panic("not implemented") }
func (sm *EngineSM) Snapshot() ([]byte, error) { panic("not implemented") }
func (sm *EngineSM) Restore(data []byte) error { panic("not implemented") }
