package utils

import (
	"errors"
	"hash/fnv"
	"math"
)

// BloomFilter is a space-efficient probabilistic data structure used to
// test whether a key might exist in an SSTable, avoiding unnecessary disk reads.
type BloomFilter struct {
	bits []byte
	k    uint32 // number of hash functions
}

// NewBloomFilter creates a Bloom filter sized for nKeys expected keys at
// the given false-positive rate (e.g. 0.01 for 1%).
func NewBloomFilter(nKeys int, fpRate float64) *BloomFilter {
	if nKeys < 1 {
		nKeys = 1
	}
	if fpRate <= 0 || fpRate >= 1 {
		fpRate = 0.01
	}
	m := -float64(nKeys) * math.Log(fpRate) / (math.Log(2) * math.Log(2))
	k := m / float64(nKeys) * math.Log(2)

	if m < 1 {
		m = 1
	}
	if k < 1 {
		k = 1
	}
	if k > 30 {
		k = 30
	}

	bits := make([]byte, int(math.Ceil(m/8)))
	return &BloomFilter{bits: bits, k: uint32(k)}
}

// Add inserts key into the filter.
func (bf *BloomFilter) Add(key []byte) {
	h := hashKey(key)
	delta := (h >> 17) | (h << 15) // rotate right 17 bits
	m := uint32(len(bf.bits) * 8)
	for i := uint32(0); i < bf.k; i++ {
		bitPos := h % m
		bf.bits[bitPos/8] |= 1 << (bitPos % 8)
		h += delta
	}
}

// MayContain returns false if the key is definitely not in the set,
// or true if it might be.
func (bf *BloomFilter) MayContain(key []byte) bool {
	h := hashKey(key)
	delta := (h >> 17) | (h << 15)
	m := uint32(len(bf.bits) * 8)
	for i := uint32(0); i < bf.k; i++ {
		bitPos := h % m
		if bf.bits[bitPos/8]&(1<<(bitPos%8)) == 0 {
			return false
		}
		h += delta
	}
	return true
}

// Encode serialises the filter to bytes (written into SSTable filter block).
func (bf *BloomFilter) Encode() []byte {
	buf := make([]byte, 1+len(bf.bits))
	buf[0] = byte(bf.k)
	copy(buf[1:], bf.bits)
	return buf
}

// DecodeBloomFilter deserialises a BloomFilter from bytes.
func DecodeBloomFilter(data []byte) (*BloomFilter, error) {
	if len(data) < 1 {
		return nil, errors.New("bloom filter data too short")
	}
	k := uint32(data[0])
	if k == 0 || k > 30 {
		return nil, errors.New("invalid bloom filter k")
	}
	bits := make([]byte, len(data)-1)
	copy(bits, data[1:])
	return &BloomFilter{bits: bits, k: k}, nil
}

func hashKey(key []byte) uint32 {
	h := fnv.New32a()
	h.Write(key)
	return h.Sum32()
}
