package core

import (
	"net/http"
	"time"

	"github.com/mmcdole/gofeed"
)

var SharedTransport = &http.Transport{
	MaxIdleConns:        100,
	MaxIdleConnsPerHost: 10,
	IdleConnTimeout:     90 * time.Second,
}

var SharedClient = &http.Client{
	Transport: SharedTransport,
	Timeout:   30 * time.Second,
}

var FeedParser = gofeed.NewParser()

func init() {
	FeedParser.Client = SharedClient
}
