package main

import (
	"fmt"
	"sync"
)

func main() {
	fmt.Println("Welcome to Mutexes and WaitGroups in Go")

	fmt.Println("\n1. WaitGroup waits for goroutines")
	demonstrateWaitGroup()

	fmt.Println("\n2. Mutex protects shared write access")
	demonstrateMutex()

	fmt.Println("\n3. RWMutex allows multiple concurrent readers")
	demonstrateRWMutex()

	fmt.Println("\n4. Critical sections should be as small as possible")
	demonstrateCriticalSection()
}

// A WaitGroup tracks unfinished goroutines.
// Add(n) registers n goroutines before they start, Done() unregisters one,
// and Wait() blocks until the counter reaches zero.
func demonstrateWaitGroup() {
	var waitGroup sync.WaitGroup

	for worker := 1; worker <= 3; worker++ {
		waitGroup.Add(1)

		go func(id int) {
			defer waitGroup.Done()
			fmt.Printf("Worker %d finished\n", id)
		}(worker)
	}

	waitGroup.Wait()
	fmt.Println("All workers have finished")
}

// A race condition occurs when goroutines access shared memory concurrently
// and at least one access writes. A Mutex gives only one goroutine exclusive
// access to its critical section at a time.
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
	fmt.Printf("Mutex-protected counter: %d\n", counter)
}

// RWMutex provides a mutually exclusive write lock and shared read locks.
// Multiple goroutines may hold RLock concurrently, but a writer cannot enter
// until all readers have released their locks.
func demonstrateRWMutex() {
	var (
		score      []int
		rwMutex    sync.RWMutex
		writerWait sync.WaitGroup
	)

	// Three writer goroutines append to the shared slice.
	for _, value := range []int{1, 2, 3} {
		writerWait.Add(1)

		go func(number int) {
			defer writerWait.Done()

			rwMutex.Lock()
			score = append(score, number)
			rwMutex.Unlock()
		}(value)
	}

	writerWait.Wait()

	// Readers can run while no writer owns the exclusive lock.
	var readerWait sync.WaitGroup
	for reader := 1; reader <= 2; reader++ {
		readerWait.Add(1)

		go func(id int) {
			defer readerWait.Done()

			rwMutex.RLock()
			fmt.Printf("Reader %d saw score: %v\n", id, score)
			rwMutex.RUnlock()
		}(reader)
	}

	readerWait.Wait()

	rwMutex.RLock()
	fmt.Printf("Final score: %v\n", score)
	rwMutex.RUnlock()
}

// Lock the smallest possible section. Do not perform network or file work
// while holding a Mutex unless that work truly must be serialized.
func demonstrateCriticalSection() {
	var (
		cache     = map[string]int{"items": 0}
		mutex     sync.Mutex
		waitGroup sync.WaitGroup
	)

	for i := 1; i <= 5; i++ {
		waitGroup.Add(1)

		go func(amount int) {
			defer waitGroup.Done()

			// Simulate work that does not need the shared data lock.
			value := amount * 10

			// Only the shared map access is in the critical section.
			mutex.Lock()
			cache["items"] += value
			mutex.Unlock()

			fmt.Printf("Prepared value %d outside the critical section\n", value)
		}(i)
	}

	waitGroup.Wait()

	mutex.Lock()
	finalValue := cache["items"]
	mutex.Unlock()

	fmt.Printf("Final cached value: %d\n", finalValue)
}
