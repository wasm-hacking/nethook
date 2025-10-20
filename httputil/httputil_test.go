package httputil

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDumpRequestOut(t *testing.T) {
	req, err := http.NewRequest("GET", "https://example.com/path?query=value", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("User-Agent", "test-agent")
	req.Header.Set("Accept", "application/json")

	dump, err := DumpRequestOut(req, false)
	if err != nil {
		t.Fatal(err)
	}

	dumpStr := string(dump)
	if !strings.Contains(dumpStr, "GET /path?query=value HTTP/1.1") {
		t.Errorf("Request line not found in dump: %s", dumpStr)
	}
	if !strings.Contains(dumpStr, "User-Agent: test-agent") {
		t.Errorf("User-Agent header not found in dump: %s", dumpStr)
	}
	if !strings.Contains(dumpStr, "Accept: application/json") {
		t.Errorf("Accept header not found in dump: %s", dumpStr)
	}
}

func TestDumpRequestOutWithBody(t *testing.T) {
	body := "test body content"
	req, err := http.NewRequest("POST", "https://example.com/api", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "text/plain")

	dump, err := DumpRequestOut(req, true)
	if err != nil {
		t.Fatal(err)
	}

	dumpStr := string(dump)
	if !strings.Contains(dumpStr, "POST /api HTTP/1.1") {
		t.Errorf("Request line not found in dump: %s", dumpStr)
	}
	if !strings.Contains(dumpStr, body) {
		t.Errorf("Body not found in dump: %s", dumpStr)
	}

	// Verify body can be read again
	bodyBytes, err := io.ReadAll(req.Body)
	if err != nil {
		t.Fatal(err)
	}
	if string(bodyBytes) != body {
		t.Errorf("Body not preserved: got %q, want %q", string(bodyBytes), body)
	}
}

func TestDumpResponse(t *testing.T) {
	resp := &http.Response{
		Status:     "200 OK",
		StatusCode: 200,
		Proto:      "HTTP/1.1",
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader("response body")),
	}
	resp.Header.Set("Content-Type", "text/html")
	resp.Header.Set("Server", "test-server")

	dump, err := DumpResponse(resp, true)
	if err != nil {
		t.Fatal(err)
	}

	dumpStr := string(dump)
	if !strings.Contains(dumpStr, "HTTP/1.1 200 OK") {
		t.Errorf("Status line not found in dump: %s", dumpStr)
	}
	if !strings.Contains(dumpStr, "Content-Type: text/html") {
		t.Errorf("Content-Type header not found in dump: %s", dumpStr)
	}
	if !strings.Contains(dumpStr, "response body") {
		t.Errorf("Body not found in dump: %s", dumpStr)
	}

	// Verify body can be read again
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if string(bodyBytes) != "response body" {
		t.Errorf("Body not preserved: got %q, want %q", string(bodyBytes), "response body")
	}
}

func TestReverseProxy(t *testing.T) {
	// Create a test server
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Backend", "true")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("backend response"))
	}))
	defer backend.Close()

	// Create a reverse proxy
	req, _ := http.NewRequest("GET", backend.URL, nil)
	proxy := NewSingleHostReverseProxy(req)

	// Test the proxy
	testReq := httptest.NewRequest("GET", "/test", nil)
	recorder := httptest.NewRecorder()

	proxy.ServeHTTP(recorder, testReq)

	if recorder.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", recorder.Code)
	}
	if recorder.Body.String() != "backend response" {
		t.Errorf("Expected 'backend response', got %q", recorder.Body.String())
	}
	if recorder.Header().Get("X-Backend") != "true" {
		t.Errorf("Expected X-Backend header to be 'true', got %q", recorder.Header().Get("X-Backend"))
	}
}

func TestChunkedReader(t *testing.T) {
	// Simulate chunked encoding
	chunked := "5\r\nhello\r\n5\r\nworld\r\n0\r\n\r\n"
	reader := NewChunkedReader(bytes.NewReader([]byte(chunked)))

	result, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}

	expected := "helloworld"
	if string(result) != expected {
		t.Errorf("Expected %q, got %q", expected, string(result))
	}
}

func TestChunkedWriter(t *testing.T) {
	var buf bytes.Buffer
	writer := NewChunkedWriter(&buf)

	data := []byte("hello")
	n, err := writer.Write(data)
	if err != nil {
		t.Fatal(err)
	}
	if n != len(data) {
		t.Errorf("Expected to write %d bytes, wrote %d", len(data), n)
	}

	err = writer.Close()
	if err != nil {
		t.Fatal(err)
	}

	result := buf.String()
	if !strings.Contains(result, "5\r\nhello\r\n") {
		t.Errorf("Expected chunked encoding, got %q", result)
	}
	if !strings.HasSuffix(result, "0\r\n\r\n") {
		t.Errorf("Expected final chunk, got %q", result)
	}
}
