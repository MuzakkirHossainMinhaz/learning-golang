package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"strings"
)

type blogPost struct {
	ID            int               `json:"id"`
	UserID        int               `json:"userId"`
	Title         string            `json:"title"`
	Body          string            `json:"body"`
	Published     bool              `json:"published"`
	InternalNotes string            `json:"-"`
	Tags          []string          `json:"tags,omitempty"`
	Metadata      map[string]string `json:"metadata,omitempty"`
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	fmt.Println("Working with JSON in Go")

	if err := encodeJSON(); err != nil {
		return err
	}
	if err := decodeJSON(); err != nil {
		return err
	}
	if err := decodeDynamicJSON(); err != nil {
		return err
	}
	if err := streamJSON(); err != nil {
		return err
	}
	if err := decodeLargeNumber(); err != nil {
		return err
	}

	return nil
}

func sampleBlogPosts() []blogPost {
	return []blogPost{
		{
			ID:            1,
			UserID:        1,
			Title:         "Getting started with Go JSON",
			Body:          "Go's encoding/json package converts between Go values and JSON.",
			Published:     true,
			InternalNotes: "This note is only for the application and is not serialized.",
			Tags:          []string{"go", "json"},
			Metadata:      map[string]string{"readingTime": "5 minutes"},
		},
		{
			ID:        2,
			UserID:    1,
			Title:     "Building a JSON API",
			Body:      "Struct tags help map Go fields to the JSON field names used by an API.",
			Tags:      []string{"go", "api"},
			Published: false,
		},
	}
}

func encodeJSON() error {
	fmt.Println("\n1. Encode blog posts as JSON")
	// Struct tags set JSON field names, "-" omits InternalNotes, and omitempty
	// skips empty slices or maps. Slices and maps encode as arrays and objects.
	compactJSON, err := json.Marshal(sampleBlogPosts())
	if err != nil {
		return fmt.Errorf("marshal blog posts: %w", err)
	}
	fmt.Printf("Compact: %s\n", compactJSON)

	prettyJSON, err := json.MarshalIndent(sampleBlogPosts(), "", "  ")
	if err != nil {
		return fmt.Errorf("marshal indented blog posts: %w", err)
	}
	fmt.Printf("Indented:\n%s\n", prettyJSON)

	return nil
}

func decodeJSON() error {
	fmt.Println("\n2. Validate and decode JSON into a struct")
	data := []byte(`{
		"userId": 1,
		"id": 1,
		"title": "Getting started with Go JSON",
		"body": "Decode a JSON blog post into a Go struct.",
		"published": true,
		"tags": ["go", "json"],
		"metadata": {"readingTime": "5 minutes"}
	}`)

	if !json.Valid(data) {
		return fmt.Errorf("sample blog post is not valid JSON")
	}
	fmt.Println("json.Valid: true")

	var decodedPost blogPost
	if err := json.Unmarshal(data, &decodedPost); err != nil {
		return fmt.Errorf("unmarshal blog post: %w", err)
	}
	fmt.Printf("Decoded struct: %+v\n", decodedPost)

	// Unmarshal reports syntax errors and type mismatches instead of silently
	// accepting invalid data.
	var invalidPost blogPost
	if err := json.Unmarshal([]byte(`{"id":"not a number"}`), &invalidPost); err != nil {
		fmt.Println("Type mismatch:", err)
	}

	return nil
}

func decodeDynamicJSON() error {
	fmt.Println("\n3. Decode JSON when the structure is not known")
	data := []byte(`{"id":1,"title":"Go and JSON","rating":4.5,"tags":["go","json"]}`)

	// Use map[string]any for arbitrary JSON objects. JSON numbers decoded into
	// any become float64 by default; arrays become []any.
	var values map[string]any
	if err := json.Unmarshal(data, &values); err != nil {
		return fmt.Errorf("unmarshal dynamic JSON: %w", err)
	}
	fmt.Printf("Object: %#v\n", values)
	fmt.Printf("rating type: %T\n", values["rating"])

	return nil
}

func streamJSON() error {
	fmt.Println("\n4. Encode and decode JSON streams")
	var buffer bytes.Buffer

	encoder := json.NewEncoder(&buffer)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(sampleBlogPosts()[0]); err != nil {
		return fmt.Errorf("encode JSON stream: %w", err)
	}
	fmt.Printf("Encoded stream:\n%s", buffer.String())

	decoder := json.NewDecoder(strings.NewReader(buffer.String()))
	decoder.DisallowUnknownFields()
	var decodedPost blogPost
	if err := decoder.Decode(&decodedPost); err != nil {
		return fmt.Errorf("decode JSON stream: %w", err)
	}
	fmt.Printf("Decoded from stream: %+v\n", decodedPost)

	// Strict decoding is useful when unexpected fields should be rejected.
	strictDecoder := json.NewDecoder(strings.NewReader(
		`{"userId":1,"id":3,"title":"New post","unexpected":true}`,
	))
	strictDecoder.DisallowUnknownFields()
	if err := strictDecoder.Decode(&decodedPost); err != nil {
		fmt.Println("Unknown field rejected:", err)
	}

	return nil
}

func decodeLargeNumber() error {
	fmt.Println("\n5. Preserve large numbers with Decoder.UseNumber")
	data := `{"id":9007199254740993}`
	decoder := json.NewDecoder(strings.NewReader(data))
	decoder.UseNumber()

	var values map[string]any
	if err := decoder.Decode(&values); err != nil {
		return fmt.Errorf("decode large number: %w", err)
	}

	id, ok := values["id"].(json.Number)
	if !ok {
		return fmt.Errorf("expected ID to be json.Number, got %T", values["id"])
	}
	fmt.Printf("ID: %s (type %T)\n", id, id)
	return nil
}
