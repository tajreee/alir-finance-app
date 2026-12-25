// Package proxy passes requests on to the services behind the gateway.
package proxy

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"
)

// Timeout is how long a service may take to answer. It is a little longer than
// the services' own limit of 10 seconds, so that their error arrives first.
const Timeout = 12 * time.Second

// maxBody is far more than any request needs, but stops someone from filling
// the memory of a service.
const maxBody = 64 << 10 // 64 KiB

// Dependencies is everything the handlers need.
type Dependencies struct {
	UserService    *url.URL
	LedgerService  *url.URL
	BudgetService  *url.URL
	ReportService  *url.URL
	Tokens         TokenVerifier
	Limiter        Limiter
	AllowedOrigins []string // websites that may use the API from a browser
	// WebServer is the host name or IP address of the web server in front of the
	// gateway. Empty means that callers connect directly.
	WebServer string
	Logger    *slog.Logger
}

// NewHandler returns the handler for every route of the gateway. An address
// that is not listed here is not reachable from outside, even if a service
// has it. The health check and public keys of a service are left out like that.
func NewHandler(d Dependencies) http.Handler {
	users := forward("user-service", d.UserService, Timeout, d.Logger)
	budget := signedIn(d.Tokens, d.Logger, forward("budget-service", d.BudgetService, Timeout, d.Logger))
	report := signedIn(d.Tokens, d.Logger, forward("report-service", d.ReportService, Timeout, d.Logger))
	ledger := signedIn(d.Tokens, d.Logger, forward("ledger-service", d.LedgerService, Timeout, d.Logger))

	api := http.NewServeMux()
	api.Handle("/api/v1/auth/", users) // open: logging in is how you get a token
	api.Handle("/api/v1/users/", signedIn(d.Tokens, d.Logger, users))
	for path, service := range map[string]http.Handler{
		"/api/v1/accounts":        ledger,
		"/api/v1/categories":      ledger,
		"/api/v1/transactions":    ledger,
		"/api/v1/recurring-rules": ledger,
		"/api/v1/budgets":         budget,
		"/api/v1/budget-alerts":   budget,
		"/api/v1/reports":         report,
	} {
		api.Handle(path, service)     // the list, such as /api/v1/accounts
		api.Handle(path+"/", service) // one of them, such as /api/v1/accounts/{id}
	}
	api.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) { writeNotFound(w) })

	mux := http.NewServeMux()
	// Only says that the gateway itself works, not the services behind it.
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	// The cheapest check comes first. CORS is on the outside, so that a
	// website can also read the errors of the checks after it.
	mux.Handle("/", behind(d.WebServer, cors(d.AllowedOrigins, limited(d.Limiter, d.Logger, api))))
	return mux
}

func writeNotFound(w http.ResponseWriter) {
	writeProblem(w, http.StatusNotFound, "This address does not exist.")
}

// forward sends requests to one service and its answers back to the caller.
func forward(name string, target *url.URL, timeout time.Duration, logger *slog.Logger) http.Handler {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil // services are reached directly
	transport.DialContext = (&net.Dialer{Timeout: 3 * time.Second}).DialContext

	proxy := &httputil.ReverseProxy{
		Transport: transport,
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(target)
			// Tells the service who the caller is. The proxy has already
			// removed any X-Forwarded-For header that the caller sent, so a
			// caller cannot pretend to have another address.
			r.SetXForwarded()
		},
		ModifyResponse: func(r *http.Response) error {
			// The path only: a query could contain private data.
			logger.Info("forwarded", "service", name, "method", r.Request.Method, "path", r.Request.URL.Path, "status", r.StatusCode)
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			if errors.Is(err, context.Canceled) {
				return // the caller has gone, so nobody reads an answer
			}
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				writeProblem(w, http.StatusRequestEntityTooLarge, "The request is too large.")
				return
			}
			// The details go to the log only: they contain internal addresses.
			logger.Error("service did not answer", "service", name, "method", r.Method, "path", r.URL.Path, "error", err)
			if tookTooLong(err) {
				writeProblem(w, http.StatusGatewayTimeout, "The service took too long. Please try again later.")
				return
			}
			writeProblem(w, http.StatusBadGateway, "The service is not available. Please try again later.")
		},
		ErrorLog: slog.NewLogLogger(logger.Handler(), slog.LevelWarn),
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// "/.." means one level up. Written as %2e%2e it gets past the list of
		// routes, and a service could then read it as an address not on the list.
		if strings.Contains(r.URL.Path, "/..") {
			writeNotFound(w)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), timeout)
		defer cancel()
		r.Body = http.MaxBytesReader(w, r.Body, maxBody)
		proxy.ServeHTTP(w, r.WithContext(ctx))
	})
}

// tookTooLong tells a slow service from one that is down. Failing to connect
// means down, even when it took a while to find out: Docker, for example, does
// not say immediately that a container is stopped.
func tookTooLong(err error) bool {
	var opErr *net.OpError
	if errors.As(err, &opErr) && opErr.Op == "dial" {
		return false
	}
	var netErr net.Error
	return errors.As(err, &netErr) && netErr.Timeout() // includes context.DeadlineExceeded
}

// writeProblem answers with an RFC 9457 error, the same format the services use.
func writeProblem(w http.ResponseWriter, status int, detail string) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(struct {
		Type   string `json:"type"`
		Title  string `json:"title"`
		Status int    `json:"status"`
		Detail string `json:"detail"`
	}{"about:blank", http.StatusText(status), status, detail})
}
