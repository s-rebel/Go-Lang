package main

import (
	"fmt"
	"time"
)

func main() {
	var today = time.Now().Weekday()
	fmt.Println("When is Saturday?")
	switch time.Saturday {
	case today + 0:
		fmt.Println("Today is Saturday")
	case today + 1:
		fmt.Println("Tommorow")
	case today + 2:
		fmt.Println("2 days after")
	default:
		fmt.Println("It's far")
	}
}
