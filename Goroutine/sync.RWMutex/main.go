package main

import (
	"fmt"
	"sync"
	"time"
)

type SafeCounter struct {
	mu sync.RWMutex
	m  map[string]int
}

// Increment increases the counter for a given key.
// Uses exclusive write lock.
func (c *SafeCounter) Inc(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.m[key]++
}

// Get returns the counter for a given key.
// Uses shared read lock.
func (c *SafeCounter) Get(key string) int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.m[key]
}

func main() {
	c := SafeCounter{m: make(map[string]int)}
	var wg sync.WaitGroup

	// Start three writer goroutines.
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 5; j++ {
				c.Inc("hello")
				time.Sleep(10 * time.Millisecond)
			}
		}(i)
	}

	// Start three reader goroutines.
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 5; j++ {
				val := c.Get("hello")
				fmt.Printf("Reader %d sees %d\n", id, val)
				time.Sleep(10 * time.Millisecond)
			}
		}(i)
	}

	wg.Wait()
	fmt.Println("Final count:", c.Get("hello"))
}
