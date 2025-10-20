//go:build wasip1

// This file is only compiled when building for WASI (wasip1).
// It automatically hooks net/http to work in WASI environments.

package cmd

import (
	// Import nethook to automatically configure HTTP networking for WASI
	// This enables DNS resolution, TLS, and sockets without any code changes.
	_ "github.com/wasm-hacking/nethook"
)

// No other code needed! The import above automatically configures:
// - DNS resolution using 1.1.1.1:53 via WASI sockets
// - TLS with embedded CA certificates
// - HTTP transport using wasip1.DialContext
//
// All existing HTTP requests in dalfox will now work in WASI environments.
