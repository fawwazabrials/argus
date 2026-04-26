package storage

import (
	"context"

	"github.com/redis/go-redis/v9"
)

// RedisQueue wraps a Redis client for publishing to the fetch stream.
type RedisQueue struct {
	client    *redis.Client
	streamKey string
}

// NewRedisQueue creates a RedisQueue connected to the given address.
func NewRedisQueue(addr string) *RedisQueue {
	panic("not implemented")
}

// Publish adds a newly discovered article to the fetch queue.
// Called by the scraper pipeline for each net-new article after dedup.
func (q *RedisQueue) Publish(ctx context.Context, articleID int64, source, url string) error {
	panic("not implemented")
}
