package utils

import (
	"bytes"
	"testing"
)

func TestEncodeDecodeInternalKey(t *testing.T) {
	userKey := []byte("hello")
	seqNum := uint64(42)
	vt := TypeValue

	ikey := EncodeInternalKey(userKey, seqNum, vt)
	decodedKey, decodedSeq, decodedType := DecodeInternalKey(ikey)

	if !bytes.Equal(decodedKey, userKey) {
		t.Fatalf("userKey mismatch: got %q, want %q", decodedKey, userKey)
	}
	if decodedSeq != seqNum {
		t.Fatalf("seqNum mismatch: got %d, want %d", decodedSeq, seqNum)
	}
	if decodedType != vt {
		t.Fatalf("type mismatch: got %d, want %d", decodedType, vt)
	}
}

func TestInternalKeyMethods(t *testing.T) {
	userKey := []byte("testkey")
	seqNum := uint64(12345)
	vt := TypeDeletion

	ikey := EncodeInternalKey(userKey, seqNum, vt)
	if !bytes.Equal(ikey.UserKey(), userKey) {
		t.Fatalf("UserKey mismatch")
	}
	if ikey.SeqNum() != seqNum {
		t.Fatalf("SeqNum mismatch")
	}
	if ikey.Type() != vt {
		t.Fatalf("Type mismatch")
	}
}

func TestCompareInternalKeys(t *testing.T) {
	k1 := EncodeInternalKey([]byte("a"), 10, TypeValue)
	k2 := EncodeInternalKey([]byte("a"), 5, TypeValue)
	k3 := EncodeInternalKey([]byte("b"), 100, TypeValue)

	// Same userKey, higher seqNum comes first (is "less")
	if CompareInternalKeys(k1, k2) >= 0 {
		t.Fatal("expected higher seqNum to sort before lower seqNum")
	}
	// Different userKey
	if CompareInternalKeys(k1, k3) >= 0 {
		t.Fatal("expected 'a' to sort before 'b'")
	}
}

func TestVarintRoundTrip(t *testing.T) {
	values := []uint64{0, 1, 127, 128, 255, 256, 16383, 16384, 123456789, ^uint64(0)}
	for _, v := range values {
		encoded := PutVarint(nil, v)
		decoded, n := DecodeVarint(encoded)
		if decoded != v {
			t.Fatalf("varint round-trip failed for %d: got %d", v, decoded)
		}
		if n != len(encoded) {
			t.Fatalf("varint length mismatch for %d: got %d, want %d", v, n, len(encoded))
		}
	}
}
