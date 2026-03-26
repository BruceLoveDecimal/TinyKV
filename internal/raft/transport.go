package raft

import "context"

// Message is a Raft RPC message (RequestVote, AppendEntries, InstallSnapshot, …).
// The exact encoding is defined in proto/kvpb/kv.proto.
type Message struct {
	Type    MessageType
	To      uint64
	From    uint64
	Term    uint64
	Payload []byte
}

// MessageType enumerates Raft message kinds.
type MessageType uint8

const (
	MsgVote           MessageType = iota
	MsgVoteResp
	MsgAppend
	MsgAppendResp
	MsgHeartbeat
	MsgHeartbeatResp
	MsgSnapshot
)

// Transport sends and receives Raft messages between nodes.
type Transport interface {
	// Send delivers msgs to their destination nodes (best-effort, async).
	Send(msgs []Message)
	// Recv returns a channel on which incoming messages are delivered.
	Recv() <-chan Message
	// Close shuts down the transport.
	Close() error
}

// GRPCTransport implements Transport over gRPC.
// Defined here as a stub; actual gRPC wiring lives in transport_grpc.go (TODO).
type GRPCTransport struct {
	nodeID uint64
	peers  map[uint64]string // nodeID → address
	// TODO: gRPC client connections, listener
}

// NewGRPCTransport creates a GRPCTransport for the local node.
func NewGRPCTransport(nodeID uint64, peers map[uint64]string) (*GRPCTransport, error) {
	panic("not implemented")
}

func (t *GRPCTransport) Send(msgs []Message)         { panic("not implemented") }
func (t *GRPCTransport) Recv() <-chan Message         { panic("not implemented") }
func (t *GRPCTransport) Close() error                { panic("not implemented") }

// dialPeer establishes a gRPC connection to the peer at addr.
func (t *GRPCTransport) dialPeer(ctx context.Context, addr string) error {
	panic("not implemented")
}
