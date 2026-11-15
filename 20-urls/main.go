package main

import (
	"fmt"
	"log"
	"net/url"
)

const exampleURL = "https://jsonplaceholder.typicode.com/posts/1?userId=1&tag=go&tag=web#comments"

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	fmt.Println("Working with URLs in Go")

	// Parse separates a URL into its components; check the error before using it.
	parsedURL, err := url.Parse(exampleURL)
	if err != nil {
		return fmt.Errorf("parse example URL: %w", err)
	}

	fmt.Println("\n1. Parse a URL into its components")
	fmt.Println("Full URL:    ", parsedURL.String())
	fmt.Println("Scheme:      ", parsedURL.Scheme)
	fmt.Println("Host:        ", parsedURL.Host)
	fmt.Println("Hostname:    ", parsedURL.Hostname())
	fmt.Println("Port:        ", parsedURL.Port())
	fmt.Println("Path:        ", parsedURL.Path)
	fmt.Println("Raw query:   ", parsedURL.RawQuery)
	fmt.Println("Fragment:    ", parsedURL.Fragment)
	fmt.Println("Is absolute: ", parsedURL.IsAbs())
	fmt.Println("Request URI: ", parsedURL.RequestURI())

	fmt.Println("\n2. Read query values")
	// ParseQuery reports malformed escapes; URL.Query is a convenient
	// alternative when the query is already trusted.
	params, err := url.ParseQuery(parsedURL.RawQuery)
	if err != nil {
		return fmt.Errorf("parse query string: %w", err)
	}
	fmt.Println("All values: ", params)
	fmt.Println("userId:     ", params.Get("userId"))
	// A key can occur more than once, so its value is a slice of strings.
	fmt.Println("tags:       ", params["tag"])

	fmt.Println("\n3. Build a JSONPlaceholder API URL")
	apiURL, err := url.Parse("https://jsonplaceholder.typicode.com/posts")
	if err != nil {
		return fmt.Errorf("parse API base URL: %w", err)
	}
	apiParams := apiURL.Query()
	apiParams.Set("userId", "1")
	apiParams.Set("_limit", "3")
	apiURL.RawQuery = apiParams.Encode() // Encode sorts keys and escapes values.
	fmt.Println(apiURL.String())

	fmt.Println("\n4. Escape individual path and query values")
	// PathEscape is for one path segment; QueryEscape is for one query value.
	fmt.Println("Path segment:", url.PathEscape("post title"))
	fmt.Println("Query value: ", url.QueryEscape("Go & URLs"))

	fmt.Println("\n5. Join paths and resolve relative references")
	postURL, err := url.JoinPath("https://jsonplaceholder.typicode.com", "posts", "1")
	if err != nil {
		return fmt.Errorf("join API path: %w", err)
	}
	fmt.Println("Joined URL: ", postURL)

	baseURL, err := url.Parse("https://jsonplaceholder.typicode.com/posts/")
	if err != nil {
		return fmt.Errorf("parse base URL: %w", err)
	}
	reference, err := url.Parse("1?userId=1")
	if err != nil {
		return fmt.Errorf("parse relative reference: %w", err)
	}
	fmt.Println("Resolved URL:", baseURL.ResolveReference(reference))

	fmt.Println("\n6. Parse an HTTP request target")
	requestTarget, err := url.ParseRequestURI("/posts/1?userId=1")
	if err != nil {
		return fmt.Errorf("parse request target: %w", err)
	}
	fmt.Println(requestTarget.RequestURI())

	return nil
}
