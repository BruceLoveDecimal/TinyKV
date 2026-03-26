// Package raft implements the Raft consensus algorithm.
package raft

import "context"

// Config holds configuration for a Raft node.
type Config struct {
	NodeID    uint64
	Peers     []uint64 // peer node IDs
	DataDir   string
	// TODO: election timeout, heartbeat interval, max log entries per message
}

// Node manages the lifecycle of a single Raft participant.
type Node struct {
	cfg    Config
	sm     StateMachine
	// TODO: raft state (currentTerm, votedFor, log, commitIndex, …)
}

// NewNode creates a Node but does not start it.
func NewNode(cfg Config, sm StateMachine) *Node {
	panic("not implemented")
}

// Start begins background goroutines for the election timer and message loop.
func (n *Node) Start(ctx context.Context) error {
	panic("not implemented")
}

// Stop gracefully shuts down the node.
func (n *Node) Stop() {
	panic("not implemented")
}

// Propose submits a command to be replicated. Blocks until committed or ctx expires.
func (n *Node) Propose(ctx context.Context, data []byte) error {
	panic("not implemented")
}

// TransferLeadership initiates a leader transfer to targetID.
func (n *Node) TransferLeadership(ctx context.Context, targetID uint64) error {
	panic("not implemented")
}
