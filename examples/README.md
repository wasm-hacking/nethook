# Examples

This directory contains example integration code for various projects.

## dalfox Integration

The file `dalfox_nethook_wasi.go` shows how to integrate nethook into dalfox using build tags.

### Usage

1. Copy `dalfox_nethook_wasi.go` to your dalfox project's `cmd/` directory:

```bash
cp examples/dalfox_nethook_wasi.go /path/to/dalfox/cmd/
```

2. Add the dependency:

```bash
cd /path/to/dalfox
go get github.com/wasm-hacking/nethook
```

3. Build for WASI:

```bash
GOOS=wasip1 GOARCH=wasm go build -o dalfox.wasm
```

4. Run:

```bash
wasmedge --allow-network dalfox.wasm url -u https://example.com
```

### Why use build tags?

The `//go:build wasip1` directive ensures that `nethook` is only imported when building for WASI. This means:

- **Native builds** (regular `go build`) don't include the WASI-specific code
- **WASI builds** (`GOOS=wasip1`) automatically get the network hooks
- No conditional compilation logic needed in your main code

### Alternative: Direct Import

If you only plan to build for WASI, you can skip the build tags and directly import in `cmd/root.go`:

```go
package cmd

import (
    // ... existing imports ...
    
    _ "github.com/wasm-hacking/nethook"
)
```

## Other Projects

The same pattern works for any Go project that uses `net/http`:

- **gobuster**: Directory/DNS bruteforcing
- **ffuf**: Web fuzzer
- **nuclei**: Vulnerability scanner
- **httpx**: HTTP toolkit

Just add the import and build for WASI!
