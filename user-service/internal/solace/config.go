// Package solace publishes events to the Solace broker.
//
// The Solace library works only on Linux and macOS, so its code is compiled
// only with the build tag "solace", which the Dockerfile sets. A normal build
// on Windows uses disabled.go instead.
package solace

// Config says where the broker is and how to log in.
type Config struct {
	Host     string // such as tcp://solace:55555
	VPN      string
	Username string
	Password string
}
