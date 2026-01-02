package main

import "fmt"

func main() {
	if 7%2 == 0 {
		fmt.Println("Even Numbers")
	} else {
		fmt.Println("Odd Numbers")
	}

	if 4%2 == 0 {
		fmt.Println("4 is divided by 2")
	}

	if 8%2 == 0 || 7%2 == 0 {
		fmt.Println("Either 8 or 7 is even")
	}

	if num := 9; num < 0 {
		fmt.Println(num, "is negative")
	} else if num < 10 {
		fmt.Println(num, "have 1 digit")
	} else {
		fmt.Println(num, "have multiple digits")
	}
}
