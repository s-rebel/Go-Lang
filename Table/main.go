package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Print("Enter the number to create the table:")
		return
	}
	args, err := strconv.Atoi(os.Args[1])
	if err != nil {
		fmt.Print("Please enter the integer value")
		return
	}
	fmt.Printf("%5s", "X")
	for i := 0; i <= args; i++ {
		fmt.Printf("%5d", i)
	}
	fmt.Println()
	for i := 0; i <= args; i++ {
		fmt.Printf("%5d", i)
		for j := 0; j <= args; j++ {
			fmt.Printf("%5d", i*j)
		}
		fmt.Println()
	}
}
