package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const baseURL = "http://localhost:8000"

// Reuse a Client; it is safe for concurrent use and manages connections.
var httpClient = &http.Client{}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	fmt.Println("HTTP GET and POST examples")
	fmt.Println("Start the companion server in 21-http-verbs/webserver before running this lesson.")

	fmt.Println("\n1. GET: request data without a body")
	if err := performGetRequest(); err != nil {
		return err
	}

	fmt.Println("\n2. POST JSON: send a structured payload")
	if err := performPostJSONRequest(); err != nil {
		return err
	}

	fmt.Println("\n3. POST form: send URL-encoded key/value data")
	if err := performPostFormRequest(); err != nil {
		return err
	}

	return nil
}

func performGetRequest() error {
	return sendRequest(http.MethodGet, baseURL+"/get", "", nil)
}

type coursePayload struct {
	CourseName string `json:"coursename"`
	Price      int    `json:"price"`
	Platform   string `json:"platform"`
}

func performPostJSONRequest() error {
	// Struct tags control the JSON field names sent to the server.
	payload := coursePayload{
		CourseName: "Let's go with Golang",
		Price:      0,
		Platform:   "Learn Code Online",
	}
	requestBody, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return fmt.Errorf("encode JSON request: %w", err)
	}

	return sendRequest(
		http.MethodPost,
		baseURL+"/post",
		"application/json",
		bytes.NewReader(requestBody),
	)
}

func performPostFormRequest() error {
	// url.Values encodes form keys and values safely. Set replaces a key's
	// values, while Add appends another value for a key.
	form := url.Values{}
	form.Set("firstname", "Muzakkir Hossain")
	form.Set("lastname", "Minhaz")
	form.Set("email", "minhaz@example.com")
	form.Add("topic", "GET")
	form.Add("topic", "POST")

	return sendRequest(
		http.MethodPost,
		baseURL+"/postform",
		"application/x-www-form-urlencoded",
		strings.NewReader(form.Encode()),
	)
}

func sendRequest(method, target, contentType string, body io.Reader) error {
	// Context deadlines let the caller cancel a request that takes too long.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	request, err := http.NewRequestWithContext(ctx, method, target, body)
	if err != nil {
		return fmt.Errorf("create %s request: %w", method, err)
	}
	request.Header.Set("Accept", "application/json")
	if contentType != "" {
		// Content-Type describes the format of the request body.
		request.Header.Set("Content-Type", contentType)
	}

	response, err := httpClient.Do(request)
	if err != nil {
		return fmt.Errorf("send %s request to %s: %w", method, target, err)
	}
	// Always close a response body so the transport can release resources.
	defer response.Body.Close()

	fmt.Printf("Status: %s\n", response.Status)
	fmt.Printf("Content-Type: %s\n", response.Header.Get("Content-Type"))
	fmt.Printf("Content-Length: %d\n", response.ContentLength)

	responseBody, err := io.ReadAll(response.Body)
	if err != nil {
		return fmt.Errorf("read %s response: %w", method, err)
	}
	fmt.Printf("Response body:\n%s\n", responseBody)

	// HTTP status errors (such as 404) are responses, not errors from Do.
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("%s request returned %s", method, response.Status)
	}

	return nil
}
