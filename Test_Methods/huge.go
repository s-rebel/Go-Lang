package main

import "fmt"

type huge struct {
	book [10000000]book
}

func (h *huge) addr() {
	fmt.Printf("%p\n", h)
}
