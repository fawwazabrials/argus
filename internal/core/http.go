package core

import (
	"net/http"
	"time"

	"github.com/mmcdole/gofeed"
)

// SharedTransport is the single http.Transport used across all plugins.
// Colly collectors and the GoFeed parser both reference this, enabling
// TCP connection reuse across concurrent scrape runs.
var SharedTransport = &http.Transport{
	MaxIdleConns:        100,
	MaxIdleConnsPerHost: 10,
	IdleConnTimeout:     90 * time.Second,
}

// SharedClient is a base http.Client wrapping the shared transport.
// Use directly for raw net/http calls in plugins.
var SharedClient = &http.Client{
	Transport: SharedTransport,
	Timeout:   30 * time.Second,
}

// FeedParser is the singleton GoFeed parser used by all RSS plugins.
// Concurrent-safe — call ParseURLWithContext directly.
var FeedParser = gofeed.NewParser()

func init() {
	FeedParser.Client = SharedClient
}
