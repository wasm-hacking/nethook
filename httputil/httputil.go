// Package httputil provides HTTP utility functions for WASI/TinyGo environments.
// This is a minimal implementation of net/http/httputil that works in constrained environments.
package httputil

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// DumpRequestOut dumps an HTTP request to a byte slice.
// This is a simplified version compatible with TinyGo and WASI.
func DumpRequestOut(req *http.Request, body bool) ([]byte, error) {
	var buf bytes.Buffer

	// Request line
	fmt.Fprintf(&buf, "%s %s %s\r\n", req.Method, req.URL.RequestURI(), req.Proto)

	// Host header (required for HTTP/1.1)
	if req.Host != "" {
		fmt.Fprintf(&buf, "Host: %s\r\n", req.Host)
	} else if req.URL.Host != "" {
		fmt.Fprintf(&buf, "Host: %s\r\n", req.URL.Host)
	}

	// Headers
	for key, values := range req.Header {
		for _, value := range values {
			fmt.Fprintf(&buf, "%s: %s\r\n", key, value)
		}
	}

	// End of headers
	buf.WriteString("\r\n")

	// Body (if requested and present)
	if body && req.Body != nil {
		bodyBytes, err := io.ReadAll(req.Body)
		if err != nil {
			return nil, err
		}
		buf.Write(bodyBytes)

		// Restore the body for potential re-reading
		req.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
	}

	return buf.Bytes(), nil
}

// DumpRequest dumps an HTTP request to a byte slice (server-side version).
// This is a simplified version compatible with TinyGo and WASI.
func DumpRequest(req *http.Request, body bool) ([]byte, error) {
	return DumpRequestOut(req, body)
}

// DumpResponse dumps an HTTP response to a byte slice.
// This is a simplified version compatible with TinyGo and WASI.
func DumpResponse(resp *http.Response, body bool) ([]byte, error) {
	var buf bytes.Buffer

	// Status line
	fmt.Fprintf(&buf, "%s %s\r\n", resp.Proto, resp.Status)

	// Headers
	for key, values := range resp.Header {
		for _, value := range values {
			fmt.Fprintf(&buf, "%s: %s\r\n", key, value)
		}
	}

	// End of headers
	buf.WriteString("\r\n")

	// Body (if requested and present)
	if body && resp.Body != nil {
		bodyBytes, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, err
		}
		buf.Write(bodyBytes)

		// Restore the body for potential re-reading
		resp.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
	}

	return buf.Bytes(), nil
}

// ReverseProxy is a minimal implementation for WASI/TinyGo.
// This is NOT a full implementation - only basic functionality.
type ReverseProxy struct {
	Director  func(*http.Request)
	Transport http.RoundTripper
}

// NewSingleHostReverseProxy creates a simple reverse proxy.
func NewSingleHostReverseProxy(target *http.Request) *ReverseProxy {
	return &ReverseProxy{
		Director: func(req *http.Request) {
			req.URL.Scheme = target.URL.Scheme
			req.URL.Host = target.URL.Host
		},
	}
}

// ServeHTTP handles the HTTP request for the reverse proxy.
func (p *ReverseProxy) ServeHTTP(rw http.ResponseWriter, req *http.Request) {
	if p.Director != nil {
		p.Director(req)
	}

	transport := p.Transport
	if transport == nil {
		transport = http.DefaultTransport
	}

	resp, err := transport.RoundTrip(req)
	if err != nil {
		http.Error(rw, "Bad Gateway", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	// Copy headers
	for key, values := range resp.Header {
		for _, value := range values {
			rw.Header().Add(key, value)
		}
	}

	rw.WriteHeader(resp.StatusCode)
	io.Copy(rw, resp.Body)
}

// ClientConn is a stub for compatibility (not fully implemented).
type ClientConn struct {
	r *bufio.Reader
	w *bufio.Writer
}

// ServerConn is a stub for compatibility (not fully implemented).
type ServerConn struct {
	r *bufio.Reader
	w *bufio.Writer
}

// BufferPool is an interface for getting and returning byte buffers.
type BufferPool interface {
	Get() []byte
	Put([]byte)
}

// ErrLineTooLong is returned when reading a line that exceeds the buffer size.
var ErrLineTooLong = fmt.Errorf("header line too long")

// ErrPersistEOF is returned when a persistent connection is closed.
var ErrPersistEOF = fmt.Errorf("persistent connection closed")

// ErrClosed is returned when an operation is performed on a closed connection.
var ErrClosed = fmt.Errorf("connection closed")

// ErrPipeline is returned when a pipelined request is not supported.
var ErrPipeline = fmt.Errorf("pipeline not supported")

// NewChunkedReader creates a reader that reads HTTP chunked encoding.
func NewChunkedReader(r io.Reader) io.Reader {
	return &chunkedReader{r: bufio.NewReader(r)}
}

// NewChunkedWriter creates a writer that writes HTTP chunked encoding.
func NewChunkedWriter(w io.Writer) io.WriteCloser {
	return &chunkedWriter{w: w}
}

type chunkedReader struct {
	r        *bufio.Reader
	n        uint64
	err      error
	buf      [2]byte
	checkEnd bool
}

func (cr *chunkedReader) Read(p []byte) (n int, err error) {
	if cr.checkEnd {
		if n, err := cr.r.Read(cr.buf[:]); err == nil && n == 2 {
			if string(cr.buf[:]) != "\r\n" {
				return 0, fmt.Errorf("malformed chunked encoding")
			}
		}
		cr.checkEnd = false
	}

	if cr.n == 0 {
		if cr.err != nil {
			return 0, cr.err
		}
		line, err := cr.r.ReadString('\n')
		if err != nil {
			return 0, err
		}
		line = strings.TrimSpace(line)

		_, err = fmt.Sscanf(line, "%x", &cr.n)
		if err != nil {
			return 0, err
		}

		if cr.n == 0 {
			return 0, io.EOF
		}
	}

	if uint64(len(p)) > cr.n {
		p = p[:cr.n]
	}

	n, err = cr.r.Read(p)
	cr.n -= uint64(n)

	if cr.n == 0 {
		cr.checkEnd = true
	}

	return n, err
}

type chunkedWriter struct {
	w io.Writer
}

func (cw *chunkedWriter) Write(p []byte) (n int, err error) {
	if len(p) == 0 {
		return 0, nil
	}

	_, err = fmt.Fprintf(cw.w, "%x\r\n", len(p))
	if err != nil {
		return 0, err
	}

	n, err = cw.w.Write(p)
	if err != nil {
		return n, err
	}

	_, err = cw.w.Write([]byte("\r\n"))
	return n, err
}

func (cw *chunkedWriter) Close() error {
	_, err := cw.w.Write([]byte("0\r\n\r\n"))
	return err
}
