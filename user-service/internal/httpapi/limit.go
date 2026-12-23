package httpapi

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"math"
	"net"
	"net/http"
	"net/netip"
	"slices"
	"strconv"
	"time"
)

// Limiter counts attempts. The real one uses Redis.
type Limiter interface {
	// Allow returns 0 if the attempt is allowed, otherwise how long to wait.
	Allow(ctx context.Context, key string, limit int, window time.Duration) (time.Duration, error)
}

// rule says how many attempts are allowed in a period.
type rule struct {
	name   string
	limit  int
	window time.Duration
}

var (
	registerPerAddress = rule{"register:address", 20, time.Hour}
	loginPerAddress    = rule{"login:address", 60, 15 * time.Minute}
	// Counted per account and address together. Counting per account alone
	// would let a stranger lock someone out by failing on purpose.
	loginPerAccount   = rule{"login:account", 10, 15 * time.Minute}
	sessionPerAddress = rule{"session:address", 120, 15 * time.Minute}
)

// allowed counts an attempt. If there were too many, it answers the request
// and returns false.
func (d Dependencies) allowed(w http.ResponseWriter, r *http.Request, rule rule, subject string) bool {
	// Hashed, so Redis never contains email addresses or IP addresses.
	sum := sha256.Sum256([]byte(subject))
	wait, err := d.Limiter.Allow(r.Context(), rule.name+":"+hex.EncodeToString(sum[:]), rule.limit, rule.window)
	if err != nil {
		// Without Redis, logging in must still work. Passwords are still
		// checked, and hashing them slowly still limits guessing.
		d.Logger.WarnContext(r.Context(), "rate limiting is not working, the request is allowed", "error", err)
		return true
	}
	if wait == 0 {
		return true
	}
	d.Logger.WarnContext(r.Context(), "too many attempts", "rule", rule.name)
	w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(wait.Seconds()))))
	writeProblem(w, http.StatusTooManyRequests, "Too many attempts. Please try again later.")
	return false
}

// clientAddress returns the IP address of the caller. Behind the gateway, the
// connection comes from the gateway, which puts the caller's address in
// X-Forwarded-For. Anyone can send that header, so it only counts when the
// request really comes from the gateway.
func (d Dependencies) clientAddress(r *http.Request) string {
	sender, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	forwarded, err := netip.ParseAddr(r.Header.Get("X-Forwarded-For"))
	if err != nil || d.TrustedProxy == "" {
		return sender
	}
	// Looked up every time, because a new gateway container can get a new address.
	ctx, cancel := context.WithTimeout(r.Context(), time.Second)
	defer cancel()
	proxies, err := net.DefaultResolver.LookupHost(ctx, d.TrustedProxy)
	if err != nil || !slices.Contains(proxies, sender) {
		return sender
	}
	return forwarded.String()
}
