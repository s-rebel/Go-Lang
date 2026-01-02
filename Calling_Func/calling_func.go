package main

import "fmt"

func main() {
	x := 10
	var y int = 20

	var result = add(x, y)
	fmt.Println(result)
}

func add(num1, num2 int) int {
	return num1 + num2
}
