package main

import "fmt"

func main() {
	// var i = 1
	i := 1
	for i <= 3 {
		fmt.Println(i)
		i += 1
	}
	fmt.Println()
	for j := 0; j < 3; j++ {
		fmt.Println(j)
	}
	fmt.Println()
	for i := range 3 {
		fmt.Println("range", i)
	}
	fmt.Println()
	for {
		// fmt.Println("Loop")
		fmt.Println(`Loop\nOver`)
		break
	}
	fmt.Println()
	for j := range 6 {
		if j%2 == 0 {
			continue
		}
		fmt.Println(j)
	}
}
