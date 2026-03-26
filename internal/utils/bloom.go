package utils

// BloomFilter is a space-efficient probabilistic data structure used to
// test whether a key might exist in an SSTable, avoiding unnecessary disk reads.
type BloomFilter struct {
	// TODO: bit array + k hash functions (double-hashing trick)
}

// NewBloomFilter creates a Bloom filter sized for nKeys expected keys at
// the given false-positive rate (e.g. 0.01 for 1%).
func NewBloomFilter(nKeys int, fpRate float64) *BloomFilter {
	panic("not implemented")
}

// Add inserts key into the filter.
func (bf *BloomFilter) Add(key []byte) {
	panic("not implemented")
}

// MayContain returns false if the key is definitely not in the set,
// or true if it might be.
func (bf *BloomFilter) MayContain(key []byte) bool {
	panic("not implemented")
}

// Encode serialises the filter to bytes (written into SSTable filter block).
func (bf *BloomFilter) Encode() []byte {
	panic("not implemented")
}

// DecodeBloomFilter deserialises a BloomFilter from bytes.
func DecodeBloomFilter(data []byte) (*BloomFilter, error) {
	panic("not implemented")
}
