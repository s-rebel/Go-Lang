package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	locker := sync.Mutex{}
	cond := sync.NewCond(&locker)

	go func() {
		locker.Lock()
		cond.Wait()
		fmt.Println("Goroutine: received signal")
		locker.Unlock()
	}()

	time.Sleep(time.Second)
	locker.Lock()
	cond.Signal()
	locker.Unlock()
	fmt.Println("Main: sent signal")
}
