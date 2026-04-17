package utils

import (
	"fmt"
	"math/rand"
	"sort"
	"sync"
	"sync/atomic"
	"testing"
)

// ─── helpers ────────────────────────────────────────────────────────────────

const testArenaSize = 64 << 20 // 64 MiB, enough for all test cases

func newTestSL() *SkipList {
	return NewSkipList(NewArena(testArenaSize))
}

func key(s string) []byte  { return []byte(s) }
func val(s string) []byte  { return []byte(s) }
func keyf(i int) []byte    { return []byte(fmt.Sprintf("key%08d", i)) }
func valf(i int) []byte    { return []byte(fmt.Sprintf("val%08d", i)) }

// collectAll drains an iterator from SeekToFirst and returns all key-value pairs.
func collectAll(sl *SkipList) [][2]string {
	it := sl.NewIterator()
	it.SeekToFirst()
	var out [][2]string
	for it.Valid() {
		out = append(out, [2]string{string(it.Key()), string(it.Value())})
		it.Next()
	}
	return out
}

// ─── Arena tests ─────────────────────────────────────────────────────────────

func TestArena_BasicAlloc(t *testing.T) {
	a := NewArena(1024)
	if a.Size() != 8 {
		t.Fatalf("initial size want 8, got %d", a.Size())
	}
	if a.Cap() != 1024 {
		t.Fatalf("cap want 1024, got %d", a.Cap())
	}

	b := a.Alloc(10)
	if len(b) != 10 {
		t.Fatalf("alloc len want 10, got %d", len(b))
	}
	// Size should advance by at least 10 (aligned to 12).
	if a.Size() <= 8 {
		t.Fatalf("size did not advance after alloc")
	}
}

func TestArena_AlignedOffsets(t *testing.T) {
	a := NewArena(4096)
	for _, size := range []uint32{1, 2, 3, 4, 5, 7, 8, 9, 15, 16, 17} {
		off := a.alloc(size)
		if off%4 != 0 {
			t.Fatalf("alloc(%d) returned unaligned offset %d", size, off)
		}
	}
}

func TestArena_OOM(t *testing.T) {
	a := NewArena(16)
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic on OOM, got none")
		}
	}()
	a.Alloc(1024)
}

func TestArena_AtomicUint32(t *testing.T) {
	a := NewArena(4096)
	off := a.alloc(4)
	a.putUint32(off, 0xdeadbeef)
	if got := a.getUint32(off); got != 0xdeadbeef {
		t.Fatalf("want 0xdeadbeef got %x", got)
	}
	ok := a.casUint32(off, 0xdeadbeef, 0xcafebabe)
	if !ok {
		t.Fatal("CAS should succeed")
	}
	if got := a.getUint32(off); got != 0xcafebabe {
		t.Fatalf("after CAS want 0xcafebabe got %x", got)
	}
	ok = a.casUint32(off, 0xdeadbeef, 0x0) // wrong old value
	if ok {
		t.Fatal("CAS with wrong old value should fail")
	}
}

// ─── SkipList – basic correctness ────────────────────────────────────────────

func TestSkipList_Empty(t *testing.T) {
	sl := newTestSL()

	v, ok := sl.Get(key("missing"))
	if ok || v != nil {
		t.Fatalf("Get on empty list: want (nil,false), got (%q,%v)", v, ok)
	}

	it := sl.NewIterator()
	it.SeekToFirst()
	if it.Valid() {
		t.Fatal("iterator on empty list should be invalid")
	}
}

func TestSkipList_SinglePut(t *testing.T) {
	sl := newTestSL()
	sl.Put(key("hello"), val("world"))

	v, ok := sl.Get(key("hello"))
	if !ok {
		t.Fatal("key not found after Put")
	}
	if string(v) != "world" {
		t.Fatalf("want %q got %q", "world", v)
	}
}

func TestSkipList_MissingKey(t *testing.T) {
	sl := newTestSL()
	sl.Put(key("a"), val("1"))
	sl.Put(key("c"), val("3"))

	_, ok := sl.Get(key("b"))
	if ok {
		t.Fatal("Get should return false for absent key")
	}
}

func TestSkipList_MultiPut(t *testing.T) {
	sl := newTestSL()
	const n = 1000
	for i := 0; i < n; i++ {
		sl.Put(keyf(i), valf(i))
	}
	for i := 0; i < n; i++ {
		v, ok := sl.Get(keyf(i))
		if !ok {
			t.Fatalf("key%08d not found", i)
		}
		if string(v) != fmt.Sprintf("val%08d", i) {
			t.Fatalf("key%08d: want val%08d got %q", i, i, v)
		}
	}
}

// Inserting the same key twice results in two entries in the list.
// Get returns the first match (the one inserted later if order is deterministic,
// or either in concurrent scenarios). The important property is that both are
// present and the iterator visits both.
func TestSkipList_DuplicateKey(t *testing.T) {
	sl := newTestSL()
	sl.Put(key("dup"), val("first"))
	sl.Put(key("dup"), val("second"))

	// At least one of the two values must be returned.
	v, ok := sl.Get(key("dup"))
	if !ok {
		t.Fatal("key not found")
	}
	if string(v) != "first" && string(v) != "second" {
		t.Fatalf("unexpected value %q", v)
	}
}

// ─── SkipList – iterator ──────────────────────────────────────────────────────

func TestIterator_SeekToFirst(t *testing.T) {
	sl := newTestSL()
	keys := []string{"banana", "apple", "cherry", "date"}
	for _, k := range keys {
		sl.Put(key(k), val(k+"-v"))
	}

	entries := collectAll(sl)
	if len(entries) != len(keys) {
		t.Fatalf("want %d entries, got %d", len(keys), len(entries))
	}

	// Verify ascending key order.
	for i := 1; i < len(entries); i++ {
		if entries[i][0] <= entries[i-1][0] {
			t.Fatalf("not sorted: entries[%d]=%q <= entries[%d]=%q",
				i, entries[i][0], i-1, entries[i-1][0])
		}
	}
}

func TestIterator_MatchesExpectedOrder(t *testing.T) {
	sl := newTestSL()
	const n = 200
	for i := 0; i < n; i++ {
		sl.Put(keyf(i), valf(i))
	}

	// Keys were formatted with zero-padding so lexicographic == numeric order.
	entries := collectAll(sl)
	if len(entries) != n {
		t.Fatalf("want %d entries, got %d", n, len(entries))
	}
	for idx, e := range entries {
		want := fmt.Sprintf("key%08d", idx)
		if e[0] != want {
			t.Fatalf("position %d: want %q got %q", idx, want, e[0])
		}
	}
}

func TestIterator_SeekExact(t *testing.T) {
	sl := newTestSL()
	for i := 0; i < 100; i += 2 { // even keys only
		sl.Put(keyf(i), valf(i))
	}

	it := sl.NewIterator()

	// Seek to an existing key.
	it.Seek(keyf(40))
	if !it.Valid() {
		t.Fatal("Seek to existing key: iterator should be valid")
	}
	if string(it.Key()) != fmt.Sprintf("key%08d", 40) {
		t.Fatalf("Seek(40): got %q", it.Key())
	}

	// Seek to a missing key – should land on the next even key.
	it.Seek(keyf(51))
	if !it.Valid() {
		t.Fatal("Seek past missing key: iterator should be valid")
	}
	if string(it.Key()) != fmt.Sprintf("key%08d", 52) {
		t.Fatalf("Seek(51): want key52, got %q", it.Key())
	}

	// Seek past all keys.
	it.Seek(keyf(200))
	if it.Valid() {
		t.Fatalf("Seek past all keys: want invalid, got key=%q", it.Key())
	}
}

func TestIterator_SeekBeforeFirst(t *testing.T) {
	sl := newTestSL()
	sl.Put(key("m"), val("v"))

	it := sl.NewIterator()
	it.Seek(key("a")) // before "m"
	if !it.Valid() {
		t.Fatal("Seek before first key should land on first key")
	}
	if string(it.Key()) != "m" {
		t.Fatalf("want \"m\" got %q", it.Key())
	}
}

func TestIterator_Next(t *testing.T) {
	sl := newTestSL()
	sl.Put(key("a"), val("1"))
	sl.Put(key("b"), val("2"))
	sl.Put(key("c"), val("3"))

	it := sl.NewIterator()
	it.SeekToFirst()

	var got []string
	for it.Valid() {
		got = append(got, string(it.Key()))
		it.Next()
	}

	want := []string{"a", "b", "c"}
	for i, w := range want {
		if got[i] != w {
			t.Fatalf("position %d: want %q got %q", i, w, got[i])
		}
	}
}

// ─── SkipList – concurrent writers ───────────────────────────────────────────

// TestConcurrentPut launches goroutines that each insert a disjoint key range.
// After all goroutines complete, every key must be retrievable via Get.
func TestConcurrentPut(t *testing.T) {
	sl := NewSkipList(NewArena(128 << 20)) // 128 MiB
	const (
		goroutines = 8
		perGoroutine = 2000
	)

	var wg sync.WaitGroup
	for g := 0; g < goroutines; g++ {
		g := g
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < perGoroutine; i++ {
				k := []byte(fmt.Sprintf("g%02d-key%06d", g, i))
				v := []byte(fmt.Sprintf("g%02d-val%06d", g, i))
				sl.Put(k, v)
			}
		}()
	}
	wg.Wait()

	// Verify every key is present.
	for g := 0; g < goroutines; g++ {
		for i := 0; i < perGoroutine; i++ {
			k := []byte(fmt.Sprintf("g%02d-key%06d", g, i))
			want := fmt.Sprintf("g%02d-val%06d", g, i)
			v, ok := sl.Get(k)
			if !ok {
				t.Errorf("key %q not found", k)
				continue
			}
			if string(v) != want {
				t.Errorf("key %q: want %q got %q", k, want, v)
			}
		}
	}
}

// TestConcurrentPutGet runs writers and readers simultaneously.
// Writers insert keys; readers perform Gets on already-inserted keys.
// The test asserts that a reader never gets a corrupt/missing value for a
// key that was fully inserted before the reader started.
func TestConcurrentPutGet(t *testing.T) {
	sl := NewSkipList(NewArena(128 << 20))
	const preload = 500

	// Pre-load a baseline set of keys.
	for i := 0; i < preload; i++ {
		sl.Put(keyf(i), valf(i))
	}

	var (
		wg      sync.WaitGroup
		errCnt  uint64
		readers = 4
		writers = 4
		ops     = 2000
	)

	// Readers: continuously Get pre-loaded keys.
	for r := 0; r < readers; r++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < ops; i++ {
				idx := rand.Intn(preload)
				v, ok := sl.Get(keyf(idx))
				if !ok {
					atomic.AddUint64(&errCnt, 1)
					continue
				}
				want := fmt.Sprintf("val%08d", idx)
				if string(v) != want {
					atomic.AddUint64(&errCnt, 1)
				}
			}
		}()
	}

	// Writers: insert new keys (beyond the preload range).
	for w := 0; w < writers; w++ {
		w := w
		wg.Add(1)
		go func() {
			defer wg.Done()
			base := preload + w*ops
			for i := 0; i < ops; i++ {
				sl.Put(keyf(base+i), valf(base+i))
			}
		}()
	}

	wg.Wait()
	if errCnt > 0 {
		t.Fatalf("%d read errors during concurrent put/get", errCnt)
	}
}

// TestConcurrentIterator verifies that an iterator started after all writes
// sees a consistent, sorted snapshot (no skipped or duplicated keys).
func TestConcurrentIterator(t *testing.T) {
	sl := NewSkipList(NewArena(128 << 20))
	const n = 5000

	var wg sync.WaitGroup
	for g := 0; g < 5; g++ {
		g := g
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := g * (n / 5); i < (g+1)*(n/5); i++ {
				sl.Put(keyf(i), valf(i))
			}
		}()
	}
	wg.Wait()

	entries := collectAll(sl)
	if len(entries) != n {
		t.Fatalf("want %d entries after concurrent insert, got %d", n, len(entries))
	}

	// Must be strictly sorted.
	for i := 1; i < len(entries); i++ {
		if entries[i][0] <= entries[i-1][0] {
			t.Fatalf("not sorted at position %d: %q <= %q",
				i, entries[i][0], entries[i-1][0])
		}
	}
}

// ─── SkipList – edge cases ────────────────────────────────────────────────────

func TestSkipList_LargeKeyValue(t *testing.T) {
	sl := NewSkipList(NewArena(32 << 20))
	bigKey := make([]byte, 4096)
	bigVal := make([]byte, 8192)
	rand.Read(bigKey)
	rand.Read(bigVal)

	sl.Put(bigKey, bigVal)
	got, ok := sl.Get(bigKey)
	if !ok {
		t.Fatal("large key not found")
	}
	if string(got) != string(bigVal) {
		t.Fatal("large value mismatch")
	}
}

func TestSkipList_EmptyValue(t *testing.T) {
	sl := newTestSL()
	sl.Put(key("k"), []byte{})
	// An empty-value entry should still be findable (ok=true with nil/empty value).
	_, ok := sl.Get(key("k"))
	if !ok {
		t.Fatal("key with empty value should be found")
	}
}

// TestSkipList_RandomOrder inserts shuffled keys and confirms sorted iteration.
func TestSkipList_RandomOrder(t *testing.T) {
	sl := newTestSL()
	const n = 300

	perm := rand.Perm(n)
	for _, i := range perm {
		sl.Put(keyf(i), valf(i))
	}

	var keys []string
	it := sl.NewIterator()
	it.SeekToFirst()
	for it.Valid() {
		keys = append(keys, string(it.Key()))
		it.Next()
	}

	if len(keys) != n {
		t.Fatalf("want %d keys, got %d", n, len(keys))
	}
	if !sort.StringsAreSorted(keys) {
		t.Fatal("keys are not sorted after random-order insertion")
	}
}

// ─── Benchmark ───────────────────────────────────────────────────────────────

func BenchmarkSkipList_Put(b *testing.B) {
	sl := NewSkipList(NewArena(256 << 20))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sl.Put(keyf(i), valf(i))
	}
}

func BenchmarkSkipList_Get(b *testing.B) {
	sl := NewSkipList(NewArena(256 << 20))
	const n = 100_000
	for i := 0; i < n; i++ {
		sl.Put(keyf(i), valf(i))
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sl.Get(keyf(i % n))
	}
}

func BenchmarkSkipList_ConcurrentPut(b *testing.B) {
	sl := NewSkipList(NewArena(512 << 20))
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			sl.Put(keyf(i), valf(i))
			i++
		}
	})
}

func BenchmarkSkipList_ConcurrentPutGet(b *testing.B) {
	sl := NewSkipList(NewArena(512 << 20))
	// Pre-load
	for i := 0; i < 50_000; i++ {
		sl.Put(keyf(i), valf(i))
	}
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			if i%2 == 0 {
				sl.Put(keyf(50_000+i), valf(50_000+i))
			} else {
				sl.Get(keyf(i % 50_000))
			}
			i++
		}
	})
}
