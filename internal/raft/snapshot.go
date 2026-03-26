package raft

// SnapshotMetadata records the log position captured by a snapshot.
type SnapshotMetadata struct {
	Index uint64
	Term  uint64
}

// SnapshotManager handles creation, transmission, and installation of
// Raft snapshots. It coordinates with the StateMachine and Transport.
type SnapshotManager struct {
	node *Node
	sm   StateMachine
	// TODO: in-progress snapshot send/receive state
}

// NewSnapshotManager creates a SnapshotManager for the given node.
func NewSnapshotManager(node *Node, sm StateMachine) *SnapshotManager {
	panic("not implemented")
}

// TakeSnapshot asks the StateMachine to produce a snapshot at the given log index.
func (sm *SnapshotManager) TakeSnapshot(index uint64) (*SnapshotMetadata, error) {
	panic("not implemented")
}

// SendSnapshot streams a snapshot to the given peer node.
func (sm *SnapshotManager) SendSnapshot(peerID uint64, meta *SnapshotMetadata) error {
	panic("not implemented")
}

// ApplySnapshot installs an incoming snapshot, replacing the current state.
func (sm *SnapshotManager) ApplySnapshot(data []byte, meta SnapshotMetadata) error {
	panic("not implemented")
}
