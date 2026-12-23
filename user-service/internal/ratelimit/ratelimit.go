// Package ratelimit counts attempts in Redis and refuses too many.
//
// Redis suits this well: it counts very fast, all copies of the service share
// the same counters, and old counters disappear by themselves.
package ratelimit

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// Limiter counts attempts per key.
type Limiter struct{ client *redis.Client }

// New returns a Limiter for a URL such as redis://:password@localhost:6379/0.
// It connects when it is first used.
func New(url string) (*Limiter, error) {
	options, err := redis.ParseURL(url)
	if err != nil {
		// The original error could contain the password.
		return nil, errors.New("REDIS_URL is not a valid Redis URL")
	}
	// Redis answers in about a millisecond. If it does not, give up quickly
	// instead of making every login slow.
	options.DialTimeout = 300 * time.Millisecond
	options.ReadTimeout = 300 * time.Millisecond
	options.WriteTimeout = 300 * time.Millisecond
	options.DialerRetries = 1
	options.MaxRetries = -1 // no retries, because a retry could count twice
	options.ContextTimeoutEnabled = true
	return &Limiter{redis.NewClient(options)}, nil
}

// Close closes the connections.
func (l *Limiter) Close() error { return l.client.Close() }

// Allow counts one attempt. It returns 0 if the attempt is allowed, and
// otherwise how long to wait. The count starts again after each window, which
// Redis rounds up to whole seconds.
func (l *Limiter) Allow(ctx context.Context, key string, limit int, window time.Duration) (time.Duration, error) {
	ctx, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
	defer cancel()
	key = "user-service:ratelimit:" + key

	var count *redis.IntCmd
	var left *redis.DurationCmd
	// All three run as one unit, so a counter can never exist without an
	// expiry and block someone forever.
	_, err := l.client.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
		count = pipe.Incr(ctx, key)
		pipe.ExpireNX(ctx, key, window) // only if it has no expiry yet
		left = pipe.PTTL(ctx, key)
		return nil
	})
	if err != nil {
		return 0, fmt.Errorf("count attempt: %w", err)
	}
	if count.Val() <= int64(limit) {
		return 0, nil
	}
	return max(left.Val(), time.Millisecond), nil
}
