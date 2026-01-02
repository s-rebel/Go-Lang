package main

import (
	"fmt"
	"sync"
)

func main() {
	var m sync.Map
	m.Store("foo", 42)

	value, ok := m.Load("foo")
	if ok {
		fmt.Println("Value:", value)
	}
}
