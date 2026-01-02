package main

import "fmt"

func main() {
	var x int = 111
	y := 222

	// var result = calc(x, y)
	fmt.Println(calc(x, y))
}

func calc(num1, num2 int) (int, int, int, int) {
	var add int = num1 + num2
	var sub int = num1 - num2
	var mul int = num1 * num2
	var div int = num1 / num2
	return add, sub, mul, div
}

// func calc(num1, num2 int) (add, sub, mul, div int) {
// 	add = num1 + num2
// 	sub = num1 - num2
// 	mul = num1 * num2
// 	div = num1 / num2
// 	return
// }
