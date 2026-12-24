package proxy

import (
	"net/http"
	"slices"
)

// cors decides which websites may use the API from a browser. By default, a
// browser does not let a page read answers from another address. The headers
// below make an exception for the listed origins.
//
// Browsers send the Origin header by themselves and a page cannot change it.
// Other programs do not send it and are not affected: this protects users of
// browsers, it does not replace the access token.
func cors(origins []string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := w.Header()
		header.Add("Vary", "Origin") // a cache must not give one website the answer for another
		origin := r.Header.Get("Origin")
		if origin == "" {
			next.ServeHTTP(w, r)
			return
		}
		if !slices.Contains(origins, origin) {
			// Refused completely. Without this, the browser would hide the
			// answer from the page, but the request would still be carried out.
			writeProblem(w, http.StatusForbidden, "This website may not use the API.")
			return
		}
		header.Set("Access-Control-Allow-Origin", origin)
		header.Set("Access-Control-Allow-Credentials", "true") // allows the refresh cookie
		header.Set("Access-Control-Expose-Headers", "Retry-After")

		// Before a request with an access token, the browser first asks
		// whether it may send it: the "preflight".
		if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
			header.Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE")
			header.Set("Access-Control-Allow-Headers", "Authorization, Content-Type, Idempotency-Key")
			header.Set("Access-Control-Max-Age", "600") // do not ask again for 10 minutes
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
