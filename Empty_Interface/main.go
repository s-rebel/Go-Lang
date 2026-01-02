package main

import "fmt"

func main() {
	var any interface{}

	any = []int{1, 2, 3}
	any = map[string]int{"A": 1, "B": 2}
	any = "Hey"
	any = 3
	any = any.(int) * 3
	fmt.Println(any)
}
