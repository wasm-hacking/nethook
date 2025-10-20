// Package nethook provides automatic transparent hooking of Go's net/http for WASI environments.
//
// Simply import this package with a blank identifier to automatically configure:
//   - DNS resolution using 1.1.1.1:53 via WASI sockets
//   - TLS with embedded CA certificates
//   - HTTP transport using wasip1.DialContext
//
// Usage:
//
//	import _ "github.com/wasm-hacking/nethook"
//
// After importing, all standard net/http operations (http.Get, http.Post, etc.)
// will work transparently in WASI environments without any code changes.
//
// This package is designed for the wasm-hacking project to enable easy porting
// of Go security tools to WebAssembly.
package nethook

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	_ "embed"
	"net"
	"net/http"

	_ "github.com/stealthrocket/net/http" // Base hook for wasip1
	"github.com/stealthrocket/net/wasip1"
)

//go:embed cacert.pem
var caCertsPEM []byte

// init automatically configures net/http for WASI environments.
// This function runs automatically when the package is imported.
func init() {
	// Hook 1: Override DNS resolver to use 1.1.1.1:53 instead of [::1]:53
	// This is necessary because many WASI runtimes don't support IPv6 localhost
	net.DefaultResolver = &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			// Force use of Cloudflare DNS (1.1.1.1:53)
			return wasip1.DialContext(ctx, network, "1.1.1.1:53")
		},
	}

	// Hook 2: Load embedded CA certificates
	certPool := x509.NewCertPool()
	if !certPool.AppendCertsFromPEM(caCertsPEM) {
		panic("nethook: failed to parse embedded CA certificates")
	}

	// Hook 3: Replace default HTTP transport with WASI-compatible one
	http.DefaultTransport = &http.Transport{
		DialContext: wasip1.DialContext,
		TLSClientConfig: &tls.Config{
			RootCAs: certPool,
		},
	}
}
