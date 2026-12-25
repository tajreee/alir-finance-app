package proxy

import (
	"context"
	"net"
	"net/http"
	"net/netip"
	"slices"
	"time"
)

// behind finds out who is really calling when a web server stands in front of
// the gateway, as on a public server. Every connection then comes from the web
// server, which puts the caller's address in X-Forwarded-For. Without this, all
// callers would share one limit.
//
// Anyone can send that header, so it only counts when the connection comes from
// webServer, a host name or IP address. Empty means that there is none.
func behind(webServer string, next http.Handler) http.Handler {
	if webServer == "" {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if address, ok := reported(r, webServer); ok {
			// From here on, it looks as if the caller were connected directly.
			r = r.WithContext(r.Context()) // a copy: a handler must not change the original
			r.RemoteAddr = net.JoinHostPort(address, "0")
		}
		next.ServeHTTP(w, r)
	})
}

func reported(r *http.Request, webServer string) (string, bool) {
	sender, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return "", false
	}
	// Exactly one address: the web server drops whatever the caller sent.
	caller, err := netip.ParseAddr(r.Header.Get("X-Forwarded-For"))
	if err != nil || len(r.Header.Values("X-Forwarded-For")) != 1 {
		return "", false
	}
	// Looked up every time, because a new container can get a new address.
	ctx, cancel := context.WithTimeout(r.Context(), time.Second)
	defer cancel()
	known, err := net.DefaultResolver.LookupHost(ctx, webServer)
	if err != nil || !slices.Contains(known, sender) {
		return "", false
	}
	return caller.String(), true
}
