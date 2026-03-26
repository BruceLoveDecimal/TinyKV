package txn

import "sync"

// WatermarkType distinguishes read vs commit watermarks.
type WatermarkType uint8

const (
	ReadWatermark   WatermarkType = iota
	CommitWatermark               // also called "done watermark"
)

// Watermark tracks the lowest in-flight timestamp of a given type.
// It is used to determine when it is safe to GC old versions or to
// advance a read snapshot.
//
// Conceptually this is a min-heap of pending timestamps; once all
// timestamps ≤ T are done, the watermark advances to T.
type Watermark struct {
	mu      sync.Mutex
	pending map[uint64]int // ts → reference count
	doneTs  uint64
}

// NewWatermark creates a Watermark starting at the given base timestamp.
func NewWatermark(baseTs uint64) *Watermark {
	panic("not implemented")
}

// Begin marks ts as in-flight.
func (w *Watermark) Begin(ts uint64) {
	panic("not implemented")
}

// Done marks ts as finished and may advance the watermark.
func (w *Watermark) Done(ts uint64) {
	panic("not implemented")
}

// DoneUntil returns the highest timestamp T such that all ts ≤ T are done.
func (w *Watermark) DoneUntil() uint64 {
	panic("not implemented")
}

// WaitForMark blocks until the watermark advances to at least ts.
func (w *Watermark) WaitForMark(ts uint64) {
	panic("not implemented")
}
