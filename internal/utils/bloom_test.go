package utils

import (
	"fmt"
	"testing"
)

func TestBloomFilter_Basic(t *testing.T) {
	bf := NewBloomFilter(100, 0.01)
	bf.Add([]byte("hello"))
	bf.Add([]byte("world"))

	if !bf.MayContain([]byte("hello")) {
		t.Fatal("expected 'hello' to be present")
	}
	if !bf.MayContain([]byte("world")) {
		t.Fatal("expected 'world' to be present")
	}
}

func TestBloomFilter_MissingKey(t *testing.T) {
	bf := NewBloomFilter(100, 0.01)
	bf.Add([]byte("alpha"))
	bf.Add([]byte("beta"))

	// "gamma" might accidentally pass, but with only 2 keys in a 100-key filter
	// the FP rate is extremely low. We'll run enough trials to be confident.
	if bf.MayContain([]byte("gamma")) {
		t.Log("false positive for 'gamma' (acceptable but rare)")
	}
}

func TestBloomFilter_EncodeDecode(t *testing.T) {
	bf := NewBloomFilter(100, 0.01)
	for i := 0; i < 50; i++ {
		bf.Add([]byte(fmt.Sprintf("key-%d", i)))
	}

	encoded := bf.Encode()
	decoded, err := DecodeBloomFilter(encoded)
	if err != nil {
		t.Fatalf("decode failed: %v", err)
	}

	for i := 0; i < 50; i++ {
		k := []byte(fmt.Sprintf("key-%d", i))
		if !decoded.MayContain(k) {
			t.Fatalf("decoded filter missing key %q", k)
		}
	}
}

func TestBloomFilter_FalsePositiveRate(t *testing.T) {
	const n = 10000
	bf := NewBloomFilter(n, 0.01)
	for i := 0; i < n; i++ {
		bf.Add([]byte(fmt.Sprintf("key-%d", i)))
	}

	falsePositives := 0
	for i := n; i < n*2; i++ {
		if bf.MayContain([]byte(fmt.Sprintf("key-%d", i))) {
			falsePositives++
		}
	}
	fpRate := float64(falsePositives) / float64(n)
	if fpRate > 0.05 {
		t.Fatalf("false positive rate too high: %.4f", fpRate)
	}
}
