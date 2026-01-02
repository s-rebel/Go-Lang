package main

import "fmt"

func main() {
	type number struct {
		x, y int
	}
	var n number = number{10, 20}
	n1 := n
	n1.x = 777
	fmt.Println(n.x, n.y)
	fmt.Println(n1.x, n1.y)
}
