package proxy

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"log/slog"
	"math"
	"net"
	"net/http"
	"strconv"
	"time"
)

// Limiter counts requests. The real one uses Redis.
type Limiter interface {
	// Allow returns 0 if the request is allowed, otherwise how long to wait.
	Allow(ctx context.Context, key string, limit int, window time.Duration) (time.Duration, error)
}

// Far more than a person needs, but it stops a program that floods the
// services. Logins have a stricter limit of their own in user-service.
const (
	requestLimit  = 300
	requestWindow = time.Minute
)

// limited refuses callers that send too many requests.
func limited(limiter Limiter, logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// The gateway is the front door, so the connection comes from the
		// caller. An X-Forwarded-For header here would be the caller's own.
		address, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			address = r.RemoteAddr
		}
		sum := sha256.Sum256([]byte(address)) // Redis never contains IP addresses
		wait, err := limiter.Allow(r.Context(), "address:"+hex.EncodeToString(sum[:]), requestLimit, requestWindow)
		if err != nil {
			// Without Redis the app must still work, only without this limit.
			logger.Warn("rate limiting is not working, the request is allowed", "error", err)
		}
		if err != nil || wait == 0 {
			next.ServeHTTP(w, r)
			return
		}
		logger.Warn("too many requests", "method", r.Method, "path", r.URL.Path)
		w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(wait.Seconds()))))
		writeProblem(w, http.StatusTooManyRequests, "Too many requests. Please try again later.")
	})
}
