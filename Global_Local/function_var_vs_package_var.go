package main

import "fmt"

var x = 100

func test() {
	var x = 777
	fmt.Println("From test function", x)
}

func main() {
	test()
	fmt.Println("From main function", x)
}
