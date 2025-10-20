# nethook

[![Go Reference](https://pkg.go.dev/badge/github.com/wasm-hacking/nethook.svg)](https://pkg.go.dev/github.com/wasm-hacking/nethook)

**Transparent net/http hooking for Go WebAssembly (WASI) environments.**

Part of the [wasm-hacking](https://github.com/wasm-hacking) project to port security tools to WebAssembly.

## 🎯 What it does

By simply importing `nethook`, your Go code automatically gets:

- ✅ **DNS resolution**: Uses `1.1.1.1:53` instead of IPv6 localhost `[::1]:53`
- ✅ **TLS support**: Embedded CA certificates (no need for `/etc/ssl/`)
- ✅ **WASI sockets**: Uses `wasip1.DialContext` from stealthrocket/net
- ✅ **httputil package**: TinyGo-compatible implementation of `net/http/httputil`

## 📦 Installation

```bash
go get github.com/wasm-hacking/nethook
```

## 🚀 Usage

### Basic Usage

Just add a blank import to your main package:

```go
package main

import (
    "fmt"
    "net/http"
    
    _ "github.com/wasm-hacking/nethook" // 🎯 Magic import!
)

func main() {
    // http.Get now works out-of-the-box in WASI!
    resp, err := http.Get("https://httpbin.org/anything")
    if err != nil {
        panic(err)
    }
    defer resp.Body.Close()
    
    fmt.Println("Status:", resp.Status)
}
```

### Using httputil (TinyGo Compatible)

For TinyGo builds, use our compatible httputil implementation:

```go
package main

import (
    "fmt"
    "net/http"
    
    _ "github.com/wasm-hacking/nethook"
    "github.com/wasm-hacking/nethook/httputil" // TinyGo-compatible httputil
)

func main() {
    req, _ := http.NewRequest("GET", "https://example.com", nil)
    dump, _ := httputil.DumpRequestOut(req, false)
    fmt.Println(string(dump))
}
```

**Build for WASI:**

```bash
GOOS=wasip1 GOARCH=wasm go build -o app.wasm
```

**Run with WasmEdge (or Wasmer, wazero, etc.):**

```bash
wasmedge --allow-network app.wasm
```

## 🔧 How it works

The `nethook` package uses Go's `init()` function to:

1. **Override `net.DefaultResolver`**: Forces DNS queries to use `1.1.1.1:53` via WASI sockets
2. **Load CA certificates**: Embeds Mozilla's CA bundle (from [curl.se](https://curl.se/ca/cacert.pem))
3. **Replace `http.DefaultTransport`**: Uses `wasip1.DialContext` for all HTTP connections

Result: **Any Go code using `http.Get`, `http.Post`, `http.Client` works transparently in WASI.**

## 🎯 Use Cases

Perfect for porting security tools to WebAssembly:

- **[dalfox](https://github.com/hahwul/dalfox)**: XSS scanner
- **gobuster**: Directory/DNS bruteforcer
- **nuclei**: Vulnerability scanner
- **ffuf**: Web fuzzer
- Any Go tool that needs HTTP/HTTPS

## 🔒 Requirements

- **Go 1.21+** (for `GOOS=wasip1`)
- **WASI runtime with socket support**:
  - ✅ WasmEdge 0.15.0+
  - ✅ Wasmer (with experimental socket support)
  - ✅ wazero
  - ❌ wasmtime (no socket support yet)

## 📝 Example: Porting dalfox

**Before** (native binary):

```go
package main

import "net/http"

func main() {
    resp, _ := http.Get("https://example.com")
    // ...
}
```

**After** (WASI binary):

```go
package main

import (
    "net/http"
    _ "github.com/wasm-hacking/nethook" // ← Only change needed!
)

func main() {
    resp, _ := http.Get("https://example.com")
    // Same code, now works in WASI!
}
```

Then build:

```bash
GOOS=wasip1 GOARCH=wasm go build -o dalfox.wasm
```

## ⚙️ Configuration

Currently, DNS is hardcoded to `1.1.1.1:53`. To customize:

```go
import (
    "context"
    "net"
    "github.com/stealthrocket/net/wasip1"
)

func init() {
    net.DefaultResolver = &net.Resolver{
        PreferGo: true,
        Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
            return wasip1.DialContext(ctx, network, "8.8.8.8:53") // Google DNS
        },
    }
}
```

## 📊 Overhead

- **Binary size increase**: ~220KB (embedded CA certificates)
- **Runtime overhead**: Minimal (just standard Go init)

## 🤝 Contributing

Part of [github.com/wasm-hacking](https://github.com/wasm-hacking) - contributions welcome!

## 📄 License

MIT License - see [LICENSE](LICENSE) for details.

## 🙏 Credits

- [stealthrocket/net](https://github.com/dispatchrun/net) - WASI socket bindings
- [curl CA bundle](https://curl.se/ca/cacert.pem) - Mozilla CA certificates
- Part of the [wasm-hacking](https://github.com/wasm-hacking) project

## 🔗 Related Projects

- [wasm-hacking/dalfox](https://github.com/wasm-hacking/dalfox) - XSS scanner in WASM
- [stealthrocket/net](https://github.com/dispatchrun/net) - WASI networking for Go

---

**Made with 💜 by the wasm-hacking community**
