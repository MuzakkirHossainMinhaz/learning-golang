package main

import (
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

func main() {
	fmt.Println("Welcome to Goroutines and Concurrency in Go")

	fmt.Println("\n1. Basic goroutine with WaitGroup")
	demonstrateBasicGoroutines()

	fmt.Println("\n2. Concurrent HTTP requests")
	checkWebsiteStatus()

	fmt.Println("\n3. Sending and receiving values with channels")
	demonstrateChannels()

	fmt.Println("\n4. Protecting shared data with sync.Mutex")
	demonstrateMutex()

	fmt.Println("\n5. Timing out a channel receive with select")
	demonstrateSelect()
}

// A goroutine is a lightweight concurrent function call. Start it with go.
// A WaitGroup waits until a collection of goroutines has finished.
func demonstrateBasicGoroutines() {
	var waitGroup sync.WaitGroup

	for i := 1; i <= 3; i++ {
		waitGroup.Add(1) // Add before starting the goroutine.

		go func(worker int) {
			defer waitGroup.Done() // Always decrement when this goroutine exits.

			fmt.Printf("Worker %d is running\n", worker)
			time.Sleep(20 * time.Millisecond)
			fmt.Printf("Worker %d finished\n", worker)
		}(i)
	}

	waitGroup.Wait() // Blocks until Done has been called for every goroutine.
}

type websiteResult struct {
	url        string
	statusCode int
	err        error
}

// This example uses a WaitGroup to synchronize goroutines and a channel to
// safely collect their results.
func checkWebsiteStatus() {
	websites := []string{
		"https://minhaz.pro.bd",
		"https://go.dev",
		"https://google.com",
		"https://facebook.com",
		"https://github.com",
	}

	results := make(chan websiteResult, len(websites))
	var waitGroup sync.WaitGroup
	client := &http.Client{Timeout: 10 * time.Second}

	for _, website := range websites {
		waitGroup.Add(1)

		go func(url string) {
			defer waitGroup.Done()
			results <- getStatusCode(client, url)
		}(website)
	}

	// A separate goroutine closes the channel after all workers finish.
	go func() {
		waitGroup.Wait()
		close(results)
	}()

	// Range receives until the channel is closed. The results appear in
	// completion order because multiple HTTP requests run concurrently.
	for result := range results {
		if result.err != nil {
			fmt.Printf("Request failed for %s: %v\n", result.url, result.err)
			continue
		}
		fmt.Printf("%d status code for %s\n", result.statusCode, result.url)
	}
}

func getStatusCode(client *http.Client, endpoint string) websiteResult {
	response, err := client.Get(endpoint)
	if err != nil {
		return websiteResult{url: endpoint, err: err}
	}
	defer response.Body.Close()

	// Drain and discard the body so the HTTP transport can reuse the connection.
	_, _ = io.Copy(io.Discard, response.Body)

	return websiteResult{
		url:        endpoint,
		statusCode: response.StatusCode,
	}
}

// Channels are typed pipes for goroutines to send and receive values.
// Closing a channel means no more values will be sent, not that no received
// values remain.
func demonstrateChannels() {
	messages := make(chan string, 3)

	go func() {
		defer close(messages)

		messages <- "first"
		messages <- "second"
		messages <- "third"
	}()

	for message := range messages {
		fmt.Println("Received:", message)
	}
}

// A mutex (mutual exclusion lock) prevents concurrent goroutines from reading
// and writing the same data at the same time.
func demonstrateMutex() {
	const workerCount = 100

	var (
		counter   int
		mutex     sync.Mutex
		waitGroup sync.WaitGroup
	)

	for i := 0; i < workerCount; i++ {
		waitGroup.Add(1)

		go func() {
			defer waitGroup.Done()

			mutex.Lock()
			counter++
			mutex.Unlock()
		}()
	}

	waitGroup.Wait()
	fmt.Printf("Counter after %d concurrent increments: %d\n", workerCount, counter)
}

// select waits on multiple channel operations. It is useful for enforcing a
// timeout or choosing whichever communication is ready first.
func demonstrateSelect() {
	answer := make(chan string, 1)

	go func() {
		time.Sleep(20 * time.Millisecond)
		answer <- "the response arrived"
	}()

	select {
	case message := <-answer:
		fmt.Println("Channel result:", message)
	case <-time.After(100 * time.Millisecond):
		fmt.Println("Timed out waiting for the response")
	}
}
