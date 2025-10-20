# Usage Guide

## Quick Start

### 1. Add to your project

```bash
go get github.com/wasm-hacking/nethook
```

### 2. Import in your main package

```go
import _ "github.com/wasm-hacking/nethook"
```

### 3. Build for WASI

```bash
GOOS=wasip1 GOARCH=wasm go build -o myapp.wasm
```

### 4. Run with a WASI runtime

```bash
# WasmEdge (recommended)
wasmedge --allow-network myapp.wasm

# Wasmer
wasmer run --net myapp.wasm

# wazero (via CLI)
wazero run --listen-network myapp.wasm
```

## Integration Examples

### Example 1: Simple HTTP Client

```go
package main

import (
    "fmt"
    "io"
    "net/http"
    
    _ "github.com/wasm-hacking/nethook"
)

func main() {
    resp, err := http.Get("https://api.github.com/users/octocat")
    if err != nil {
        panic(err)
    }
    defer resp.Body.Close()
    
    body, _ := io.ReadAll(resp.Body)
    fmt.Println(string(body))
}
```

### Example 2: HTTP Client with Custom Headers

```go
package main

import (
    "fmt"
    "net/http"
    
    _ "github.com/wasm-hacking/nethook"
)

func main() {
    client := &http.Client{}
    req, _ := http.NewRequest("GET", "https://httpbin.org/headers", nil)
    req.Header.Add("User-Agent", "MyWASMApp/1.0")
    req.Header.Add("X-Custom-Header", "value")
    
    resp, err := client.Do(req)
    if err != nil {
        panic(err)
    }
    defer resp.Body.Close()
    
    fmt.Println("Status:", resp.Status)
}
```

### Example 3: POST Request with JSON

```go
package main

import (
    "bytes"
    "encoding/json"
    "fmt"
    "net/http"
    
    _ "github.com/wasm-hacking/nethook"
)

type Payload struct {
    Name  string `json:"name"`
    Email string `json:"email"`
}

func main() {
    data := Payload{
        Name:  "John Doe",
        Email: "john@example.com",
    }
    
    jsonData, _ := json.Marshal(data)
    
    resp, err := http.Post(
        "https://httpbin.org/post",
        "application/json",
        bytes.NewBuffer(jsonData),
    )
    if err != nil {
        panic(err)
    }
    defer resp.Body.Close()
    
    fmt.Println("Status:", resp.Status)
}
```

### Example 4: Porting dalfox

In `cmd/root.go` or your main entry point:

```go
package cmd

import (
    _ "github.com/wasm-hacking/nethook" // Add this line
    
    // ... rest of your imports
)

// Rest of your code remains unchanged!
```

Then build:

```bash
GOOS=wasip1 GOARCH=wasm go build -o dalfox.wasm
```

## Build Tags

You can use build tags to conditionally include nethook only for WASI builds:

```go
//go:build wasip1

package main

import _ "github.com/wasm-hacking/nethook"
```

Then create a separate main file for native builds without the import.

## Troubleshooting

### DNS Resolution Fails

Make sure your WASI runtime supports sockets and has network access enabled:

```bash
# WasmEdge - always requires --allow-network
wasmedge --allow-network app.wasm

# Wasmer - requires --net flag
wasmer run --net app.wasm
```

### TLS Certificate Errors

If you get certificate errors, the embedded CA bundle might be outdated. Update `cacert.pem`:

```bash
curl -o cacert.pem https://curl.se/ca/cacert.pem
```

### Import Cycle

If you get import cycle errors, make sure you're importing nethook with a blank identifier:

```go
import _ "github.com/wasm-hacking/nethook"  // Correct
import "github.com/wasm-hacking/nethook"    // Wrong!
```

## Performance Tips

1. **Binary Size**: The embedded CA certificates add ~220KB. If size is critical, consider using a custom CA bundle with only the certificates you need.

2. **DNS Caching**: The current implementation doesn't cache DNS results. For production use, consider implementing your own resolver with caching.

3. **Connection Pooling**: `http.DefaultTransport` uses connection pooling by default, which works in WASI.

## Advanced Configuration

### Custom DNS Server

```go
package main

import (
    "context"
    "net"
    
    "github.com/stealthrocket/net/wasip1"
    _ "github.com/wasm-hacking/nethook"
)

func init() {
    // Override nethook's default DNS
    net.DefaultResolver = &net.Resolver{
        PreferGo: true,
        Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
            return wasip1.DialContext(ctx, network, "8.8.8.8:53")
        },
    }
}

// rest of your code...
```

### Custom CA Certificates

```go
package main

import (
    "crypto/tls"
    "crypto/x509"
    "net/http"
    
    _ "github.com/wasm-hacking/nethook"
)

func init() {
    // Load your custom CA
    certPool := x509.NewCertPool()
    certPool.AppendCertsFromPEM([]byte(`-----BEGIN CERTIFICATE-----
    ... your cert ...
    -----END CERTIFICATE-----`))
    
    // Override transport
    http.DefaultTransport.(*http.Transport).TLSClientConfig = &tls.Config{
        RootCAs: certPool,
    }
}
```

## See Also

- [Example code](example/main.go)
- [stealthrocket/net documentation](https://pkg.go.dev/github.com/stealthrocket/net)
- [WASI documentation](https://wasi.dev/)
