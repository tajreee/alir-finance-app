package ratelimit

import (
	"crypto/rand"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func newTestLimiter(t *testing.T) (*Limiter, string) {
	t.Helper()
	url := os.Getenv("TEST_REDIS_URL")
	if url == "" {
		t.Skip("TEST_REDIS_URL is not set")
	}
	limiter, err := New(url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = limiter.Close() })
	return limiter, "test:" + rand.Text() // expires by itself
}

func TestAllow(t *testing.T) {
	limiter, key := newTestLimiter(t)
	const window = time.Second
	allow := func(key string) time.Duration {
		t.Helper()
		wait, err := limiter.Allow(t.Context(), key, 3, window)
		if err != nil {
			t.Fatal(err)
		}
		return wait
	}
	for i := range 3 {
		if wait := allow(key); wait != 0 {
			t.Fatalf("attempt %d must wait %v", i+1, wait)
		}
	}
	wait := allow(key)
	if wait <= 0 || wait > window {
		t.Fatalf("attempt 4 must wait %v, want up to %v", wait, window)
	}
	if other := allow(key + ":other"); other != 0 {
		t.Errorf("another key must wait %v", other)
	}
	time.Sleep(wait + 50*time.Millisecond)
	if wait := allow(key); wait != 0 {
		t.Errorf("after the window an attempt must wait %v", wait)
	}
}

func TestAllowCountsSimultaneousAttempts(t *testing.T) {
	limiter, key := newTestLimiter(t)
	var allowed atomic.Int32
	var wg sync.WaitGroup
	for range 30 {
		wg.Go(func() {
			if wait, err := limiter.Allow(t.Context(), key, 10, 5*time.Second); err != nil {
				t.Error(err)
			} else if wait == 0 {
				allowed.Add(1)
			}
		})
	}
	wg.Wait()
	if allowed.Load() != 10 {
		t.Errorf("%d attempts were allowed, want 10", allowed.Load())
	}
}

func TestAllowFailsQuicklyWithoutRedis(t *testing.T) {
	limiter, err := New("redis://:hunter2@127.0.0.1:1/0")
	if err != nil {
		t.Fatal(err)
	}
	defer limiter.Close()
	start := time.Now()
	if _, err := limiter.Allow(t.Context(), "key", 1, time.Second); err == nil {
		t.Error("expected an error")
	}
	if took := time.Since(start); took > time.Second {
		t.Errorf("it took %v to give up", took)
	}
}

func TestNewHidesPassword(t *testing.T) {
	if _, err := New("http://:hunter2@localhost"); err == nil || strings.Contains(err.Error(), "hunter2") {
		t.Errorf("error = %v", err)
	}
}
