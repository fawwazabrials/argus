package core

import "context"

// WorkerPool is a semaphore-based goroutine pool with two separate limits:
// one for general HTTP scrapers and one for chromedp browser instances.
type WorkerPool struct {
	general chan struct{} // max 20 concurrent goroutines
	browser chan struct{} // max 5 concurrent chromedp instances
}

// NewPool creates a WorkerPool with the given concurrency limits.
func NewPool(general, browser int) *WorkerPool {
	panic("not implemented")
}

// Submit acquires a general worker slot and runs fn in a new goroutine.
// The slot is released when fn returns.
func (w *WorkerPool) Submit(fn func(ctx context.Context)) {
	panic("not implemented")
}

// AcquireBrowser acquires a browser worker slot.
// Must be paired with a ReleaseBrowser call.
func (w *WorkerPool) AcquireBrowser() {
	panic("not implemented")
}

// ReleaseBrowser releases a previously acquired browser worker slot.
func (w *WorkerPool) ReleaseBrowser() {
	panic("not implemented")
}
