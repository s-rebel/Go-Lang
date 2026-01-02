package main

import (
	"fmt"
	"strings"
)

func main() {
	s := "the quick brown fox jumps oover the lazy dog"
	vals := strings.Fields(s) // converts the string to slice
	fmt.Println(vals)
	fmt.Printf("%T", vals)
	fmt.Println()

	for i := 0; i < len(vals); i++ {
		fmt.Printf("#%-2d: %q\n", i+1, vals[i])
	}
}
