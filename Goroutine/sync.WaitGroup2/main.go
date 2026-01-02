package main

import (
	"fmt"
	"runtime"
	"sync"
)

var wg = sync.WaitGroup{}
var Counter = 0
var m = sync.RWMutex{}

func main() {
	runtime.GOMAXPROCS(100)
	for i := 0; i < 10; i++ {
		wg.Add(2)
		m.RLock()
		go sayHello()
		m.Lock()
		go incrCounter()
	}
	wg.Wait()
}

func sayHello() {
	// m.RLock()
	fmt.Printf("Hello from function:%#v\n", Counter)
	m.RUnlock()
	wg.Done()
}

func incrCounter() {
	// m.Lock()
	Counter++
	m.Unlock()
	wg.Done()
}
