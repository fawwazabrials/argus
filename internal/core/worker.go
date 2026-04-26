package core

import "context"

// WorkerPool is a semaphore-based goroutine pool with two separate limits:
// one for general HTTP scrapers and one for chromedp browser instances.
type WorkerPool struct {
	general chan struct{} // max N concurrent goroutines
	browser chan struct{} // max N concurrent chromedp instances
}

// NewPool creates a WorkerPool with the given concurrency limits.
func NewPool(general, browser int) *WorkerPool {
	return &WorkerPool{
		general: make(chan struct{}, general),
		browser: make(chan struct{}, browser),
	}
}

// Submit acquires a general worker slot and runs fn in a new goroutine.
// Blocks until a slot is available. The slot is released when fn returns.
func (w *WorkerPool) Submit(fn func(ctx context.Context)) {
	w.general <- struct{}{}
	go func() {
		defer func() { <-w.general }()
		fn(context.Background())
	}()
}

// AcquireBrowser acquires a browser worker slot. Blocks until one is free.
// Must be paired with a ReleaseBrowser call.
func (w *WorkerPool) AcquireBrowser() {
	w.browser <- struct{}{}
	// TODO: Implement the acquire browser
}

// ReleaseBrowser releases a previously acquired browser worker slot.
func (w *WorkerPool) ReleaseBrowser() {
	<-w.browser
}
