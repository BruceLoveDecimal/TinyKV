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
	buf := make([]byte, len(userKey)+8)
	copy(buf, userKey)
	// seqNum in 7 bytes big-endian
	buf[len(userKey)+0] = byte(seqNum >> 48)
	buf[len(userKey)+1] = byte(seqNum >> 40)
	buf[len(userKey)+2] = byte(seqNum >> 32)
	buf[len(userKey)+3] = byte(seqNum >> 24)
	buf[len(userKey)+4] = byte(seqNum >> 16)
	buf[len(userKey)+5] = byte(seqNum >> 8)
	buf[len(userKey)+6] = byte(seqNum)
	buf[len(userKey)+7] = byte(vt)
	return buf
}

// DecodeInternalKey splits an InternalKey into its components.
func DecodeInternalKey(ikey InternalKey) (userKey []byte, seqNum uint64, vt ValueType) {
	if len(ikey) < 8 {
		return nil, 0, 0
	}
	userKey = ikey[:len(ikey)-8]
	seqNum = trailerSeqNum(ikey)
	vt = ValueType(ikey[len(ikey)-1])
	return
}

// UserKey extracts just the user key from an InternalKey.
func (k InternalKey) UserKey() []byte {
	if len(k) < 8 {
		return nil
	}
	return k[:len(k)-8]
}

// SeqNum extracts the sequence number from an InternalKey.
func (k InternalKey) SeqNum() uint64 {
	return trailerSeqNum(k)
}

// Type returns the ValueType of an InternalKey.
func (k InternalKey) Type() ValueType {
	if len(k) < 8 {
		return 0
	}
	return ValueType(k[len(k)-1])
}

// CompareInternalKeys compares two InternalKeys with the ordering used by the
// storage engine and SkipList:
//
//	primary:   userKey ascending  (bytes.Compare)
//	secondary: seqNum  descending (higher seqNum = newer write = comes first)
//
// This satisfies the contract of bytes.Compare: returns negative, zero, or positive.
func CompareInternalKeys(a, b []byte) int {
	// Minimum valid InternalKey is 8 bytes (empty userKey + 8-byte trailer).
	// For robustness, fall back to raw comparison for malformed keys.
	const trailerLen = 8

	aUser, bUser := a, b
	if len(a) >= trailerLen {
		aUser = a[:len(a)-trailerLen]
	}
	if len(b) >= trailerLen {
		bUser = b[:len(b)-trailerLen]
	}

	if c := compareBytes(aUser, bUser); c != 0 {
		return c
	}

	// Same userKey: compare sequence numbers in descending order.
	// The trailer is: seqNum (7 bytes big-endian) | valueType (1 byte).
	// Higher seqNum must sort before (i.e. be "less than") lower seqNum.
	aSeq, bSeq := trailerSeqNum(a), trailerSeqNum(b)
	if aSeq > bSeq {
		return -1
	}
	if aSeq < bSeq {
		return 1
	}
	return 0
}

// trailerSeqNum extracts the 7-byte big-endian seqNum from the last 8 bytes of ikey.
// Returns 0 for keys shorter than 8 bytes.
func trailerSeqNum(ikey []byte) uint64 {
	if len(ikey) < 8 {
		return 0
	}
	t := ikey[len(ikey)-8:]
	return uint64(t[0])<<48 | uint64(t[1])<<40 | uint64(t[2])<<32 |
		uint64(t[3])<<24 | uint64(t[4])<<16 | uint64(t[5])<<8 | uint64(t[6])
}

// compareBytes is bytes.Compare inlined to avoid an import cycle risk.
func compareBytes(a, b []byte) int {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	for i := 0; i < n; i++ {
		if a[i] < b[i] {
			return -1
		}
		if a[i] > b[i] {
			return 1
		}
	}
	if len(a) < len(b) {
		return -1
	}
	if len(a) > len(b) {
		return 1
	}
	return 0
}

// PutVarint encodes v as a little-endian base-128 varint and appends it to dst.
func PutVarint(dst []byte, v uint64) []byte {
	for v >= 0x80 {
		dst = append(dst, byte(v)|0x80)
		v >>= 7
	}
	dst = append(dst, byte(v))
	return dst
}

// DecodeVarint decodes a little-endian base-128 varint from data.
// It returns the value and the number of bytes consumed.
// If the varint is incomplete, it returns what was decoded along with the
// number of bytes available.
func DecodeVarint(data []byte) (uint64, int) {
	var v uint64
	var i int
	for ; i < len(data); i++ {
		b := data[i]
		v |= uint64(b&0x7f) << (7 * i)
		if b&0x80 == 0 {
			break
		}
	}
	return v, i + 1
}
