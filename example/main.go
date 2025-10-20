package main

import (
	"fmt"
	"io"
	"net/http"

	_ "github.com/wasm-hacking/nethook" // 🎯 Magic import!
)

func main() {
	fmt.Println("Testing nethook with httpbin.org...")

	// Test HTTP GET
	resp, err := http.Get("https://httpbin.org/get")
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		panic(err)
	}

	fmt.Println("Response Status:", resp.Status)
	fmt.Println("Response Body:")
	fmt.Println(string(body))
}
