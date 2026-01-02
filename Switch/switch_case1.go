package main

import (
	"fmt"
	"time"
)

func main() {
	var today = time.Now().Weekday()
	fmt.Println(today)
	switch today {
	case time.Saturday, time.Sunday:
		fmt.Println("It's a Weekend")
	default:
		fmt.Println("It's a Weekday")
	}
}
