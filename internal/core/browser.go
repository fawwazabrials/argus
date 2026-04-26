package core

import (
	"context"

	"github.com/chromedp/chromedp"
)

// browserPool manages a pool of shared chromedp allocator contexts.
// Capped at 5 concurrent instances. Plugins must use BrowserPool.Acquire/Release
// and must not instantiate their own browser contexts.
type browserPool struct {
	sem chan struct{}
}

// BrowserPool is the global shared chromedp pool.
var BrowserPool = &browserPool{}

// Acquire acquires a browser slot and returns a chromedp allocator context.
// The caller must call Release when done.
func (b *browserPool) Acquire(ctx context.Context) (context.Context, context.CancelFunc) {
	panic("not implemented")
}

// Release returns a browser slot to the pool.
func (b *browserPool) Release() {
	panic("not implemented")
}

// ensure chromedp is imported (used by Acquire return types and allocator usage)
var _ = chromedp.NewExecAllocator
