package utils

// ValueType distinguishes a live value from a tombstone in an InternalKey.
type ValueType uint8

const (
	TypeValue    ValueType = 1 // normal Put
	TypeDeletion ValueType = 0 // tombstone
)

// InternalKey is the key format used throughout the storage engine.
// Layout: userKey | seqNum (7 bytes, big-endian) | valueType (1 byte)
type InternalKey []byte

// EncodeInternalKey encodes userKey, seqNum, and valueType into an InternalKey.
func EncodeInternalKey(userKey []byte, seqNum uint64, vt ValueType) InternalKey {
	panic("not implemented")
}

// DecodeInternalKey splits an InternalKey into its components.
func DecodeInternalKey(ikey InternalKey) (userKey []byte, seqNum uint64, vt ValueType) {
	panic("not implemented")
}

// UserKey extracts just the user key from an InternalKey.
func (k InternalKey) UserKey() []byte {
	panic("not implemented")
}

// SeqNum extracts the sequence number from an InternalKey.
func (k InternalKey) SeqNum() uint64 {
	panic("not implemented")
}

// Type returns the ValueType of an InternalKey.
func (k InternalKey) Type() ValueType {
	panic("not implemented")
}
