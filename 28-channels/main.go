package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	fmt.Println("Welcome to Channels in Go")

	fmt.Println("\n1. Unbuffered channel")
	demonstrateUnbufferedChannel()

	fmt.Println("\n2. Buffered channel")
	demonstrateBufferedChannel()

	fmt.Println("\n3. Closing and ranging over a channel")
	demonstrateClosedChannel()

	fmt.Println("\n4. Directional channels")
	demonstrateDirectionalChannels()

	fmt.Println("\n5. Multiplexing channels with select")
	demonstrateSelect()

	fmt.Println("\n6. Waiting for channel workers with WaitGroup")
	demonstrateChannelWaitGroup()
}

// An unbuffered channel provides direct synchronization: a send blocks until
// another goroutine receives, and vice versa.
func demonstrateUnbufferedChannel() {
	messages := make(chan string)

	go func() {
		messages <- "synchronized message"
	}()

	fmt.Println("Received:", <-messages)
}

// A buffered channel has capacity. Sends do not wait for a receiver until the
// buffer is full; receives do not wait until the buffer is empty.
func demonstrateBufferedChannel() {
	numbers := make(chan int, 3)

	numbers <- 10
	numbers <- 20
	numbers <- 30

	fmt.Println("Buffer length:", len(numbers))
	fmt.Println("Buffer capacity:", cap(numbers))

	for len(numbers) > 0 {
		fmt.Println("Received:", <-numbers)
	}
}

// The sender normally closes a channel to signal that no more values follow.
// Range receives until close, while the two-value receive also reports whether
// a channel is still open.
func demonstrateClosedChannel() {
	numbers := make(chan int, 4)

	go func() {
		defer close(numbers)

		for number := 1; number <= 4; number++ {
			numbers <- number
		}
	}()

	for number := range numbers {
		fmt.Println("Range received:", number)
	}

	// A receive from a closed channel yields the element type's zero value.
	value, isOpen := <-numbers
	fmt.Printf("Closed receive: value=%d, isOpen=%t\n", value, isOpen)
}

// Directional channel types restrict operations. A send-only channel accepts
// <- but cannot receive; a receive-only channel cannot send.
func demonstrateDirectionalChannels() {
	values := make(chan int, 1)

	go sendValue(values)
	fmt.Println("Directional receive:", receiveValue(values))
}

func sendValue(destination chan<- int) {
	destination <- 42
	close(destination)
}

func receiveValue(source <-chan int) int {
	value, isOpen := <-source
	if !isOpen {
		return 0
	}
	return value
}

// select waits on multiple channel operations and executes whichever case
// becomes ready first.
func demonstrateSelect() {
	fast := make(chan string)
	slow := make(chan string)

	go func() {
		time.Sleep(10 * time.Millisecond)
		fast <- "fast channel"
	}()

	go func() {
		time.Sleep(50 * time.Millisecond)
		slow <- "slow channel"
	}()

	select {
	case message := <-fast:
		fmt.Println("Selected:", message)
	case message := <-slow:
		fmt.Println("Selected:", message)
	case <-time.After(100 * time.Millisecond):
		fmt.Println("Selected: timeout")
	}
}

// WaitGroup and channels solve different parts of a concurrent program:
// channels transfer values or signals, while WaitGroup waits for goroutine
// completion.
func demonstrateChannelWaitGroup() {
	const workerCount = 3

	values := make(chan int, workerCount)
	var waitGroup sync.WaitGroup

	for worker := 1; worker <= workerCount; worker++ {
		waitGroup.Add(1)

		go func(id int) {
			defer waitGroup.Done()
			values <- id * 10
		}(worker)
	}

	go func() {
		waitGroup.Wait()
		close(values)
	}()

	for value := range values {
		fmt.Println("Worker result:", value)
	}
}
