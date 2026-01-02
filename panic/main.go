package main

import "fmt"

func main() {
	fmt.Println("Start")
	defer fmt.Println("In the middle")
	panic("Panicking something")
	fmt.Println("End")
}
