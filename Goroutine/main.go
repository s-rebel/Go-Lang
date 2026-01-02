package main

import (
	"fmt"
	"time"
)

func sayHello() {
	fmt.Println("Hello from Goroutine!")
}

func main() {
	go sayHello() // runs concurrently
	fmt.Println("Hello from Main!")
	time.Sleep(100 * time.Millisecond)

}
