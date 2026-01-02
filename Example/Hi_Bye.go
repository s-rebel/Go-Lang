package main

import "fmt"

func main() {
	x := 15
	if x%3 == 0 && x%5 == 0 {
		fmt.Println("Hi-Bye", x)
	} else if x%3 == 0 {
		fmt.Println("Hi", x)
	} else if x%5 == 0 {
		fmt.Println("Bye", x)
	} else {
		fmt.Println(x)
	}
}
