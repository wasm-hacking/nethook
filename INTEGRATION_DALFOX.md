# Integrating nethook into dalfox

This guide shows how to integrate `github.com/wasm-hacking/nethook` into the dalfox project to enable WASI builds.

## Step 1: Add dependency

In your dalfox project root:

```bash
go get github.com/wasm-hacking/nethook
```

## Step 2: Import in main entry point

Edit `dalfox/cmd/root.go` (or wherever your main initialization happens):

```go
package cmd

import (
    // ... existing imports ...
    
    _ "github.com/wasm-hacking/nethook" // 🎯 Add this line
)

// Rest of your code remains unchanged
```

## Step 3: Build for WASI

```bash
cd dalfox
GOOS=wasip1 GOARCH=wasm go build -o dalfox.wasm
```

## Step 4: Run with WasmEdge

```bash
wasmedge --allow-network dalfox.wasm url -u https://example.com
```

## That's it!

No other code changes needed. All HTTP requests in dalfox will now work transparently in WASI environments.

## Optional: Build tags for conditional compilation

If you want to keep native builds separate, use build tags:

### Create `cmd/nethook_wasi.go`:

```go
//go:build wasip1

package cmd

import _ "github.com/wasm-hacking/nethook"
```

This way, the import is only included when building for WASI.

## Testing

Test that HTTP requests work:

```bash
# Build
GOOS=wasip1 GOARCH=wasm go build -o dalfox.wasm

# Test with a simple URL scan
wasmedge --allow-network dalfox.wasm url -u "https://httpbin.org/get?name=value"
```

## Troubleshooting

### Issue: `no required module provides package`

Run:
```bash
go mod tidy
```

### Issue: DNS resolution fails

Make sure you're running with network permissions:
```bash
wasmedge --allow-network dalfox.wasm  # Note the --allow-network flag
```

### Issue: TLS certificate errors

The embedded CA bundle should cover most cases. If you encounter issues with specific certificates, open an issue at [github.com/wasm-hacking/nethook](https://github.com/wasm-hacking/nethook/issues).

## See Also

- [nethook README](https://github.com/wasm-hacking/nethook)
- [Usage guide](USAGE.md)
- [Example code](example/)
