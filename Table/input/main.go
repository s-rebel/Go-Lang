package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Expected one argument")
		return
	}
	args := os.Args[1]
	vals, _ := strconv.Atoi(args)
	fmt.Printf("%5s", "X")
	for i := 0; i <= vals; i++ {
		fmt.Printf("%5d", i)
	}
	fmt.Println()
	for i := 0; i <= vals; i++ {
		fmt.Printf("%5d", i)

		for j := 0; j <= vals; j++ {
			fmt.Printf("%5d", i*j)
		}
		fmt.Println()
	}
}
