# wasm-hacking/nethook

**Transparent HTTP networking for Go WebAssembly (WASI)**

This repository is part of the [wasm-hacking](https://github.com/wasm-hacking) project.

## What is this?

A Go module that automatically configures `net/http` to work in WASI environments. Just import it with a blank identifier (`_`) and your existing HTTP code works without changes.

## Quick Start

```go
import _ "github.com/wasm-hacking/nethook"
```

That's it! See [README.md](README.md) for full documentation.

## Project Structure

```
wasm-nethook/
├── nethook.go          # Main hook implementation
├── cacert.pem          # Embedded CA certificates
├── go.mod              # Module definition
├── README.md           # Full documentation
├── USAGE.md            # Usage guide
├── INTEGRATION_DALFOX.md  # Integration guide for dalfox
├── example/            # Example usage
│   ├── main.go
│   └── go.mod
├── Makefile            # Build targets
└── LICENSE             # MIT License
```

## Contributing

We welcome contributions! This is part of the effort to port security tools to WebAssembly.

## Related Projects

- [wasm-hacking/dalfox](https://github.com/wasm-hacking/dalfox) - XSS scanner in WASM
- [stealthrocket/net](https://github.com/dispatchrun/net) - WASI networking primitives

## License

MIT - See [LICENSE](LICENSE)
