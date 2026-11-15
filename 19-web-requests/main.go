package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

// Google's homepage returns HTML; robots.txt is a plain-text response that is
// easier to inspect in a terminal.
const url = "https://jsonplaceholder.typicode.com/posts/1"

func main() {
	fmt.Println("Making a web request in Go")

	if err := getPage(url); err != nil {
		log.Fatal(err)
	}
}

func getPage(target string) error {
	// A context deadline bounds the time spent connecting to and reading from
	// the server. Always call cancel to release resources when the request ends.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Build a request explicitly when you need a context, method, or headers.
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return fmt.Errorf("create GET request: %w", err)
	}
	request.Header.Set("User-Agent", "learning-golang-example")

	// A Client performs requests and can be reused for multiple requests.
	client := &http.Client{}
	response, err := client.Do(request)
	if err != nil {
		return fmt.Errorf("send GET request: %w", err)
	}
	// The caller must close the response body, including when reading fails.
	defer response.Body.Close()

	fmt.Printf("Response type: %T\n", response)
	fmt.Printf("Status: %s (%d)\n", response.Status, response.StatusCode)
	fmt.Printf("Content-Type: %s\n", response.Header.Get("Content-Type"))

	// ReadAll consumes the body; convert its bytes to a string to print text.
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return fmt.Errorf("read response body: %w", err)
	}
	fmt.Printf("\nResponse body:\n%s\n", body)

	// A completed HTTP exchange can still have an error status such as 404.
	// Check the status explicitly; Client.Do does not return an error for it.
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("server returned non-success status: %s", response.Status)
	}

	return nil
}
