package main

import "fmt"

var c int

// func main() {
// 	incre()
// 	incre()
// 	incre()
// 	showC()
// }

func showC() {
	if c == 0 {
		return
	}
	fmt.Printf("C will increase %d\n", c)
}

func incre() {
	c++
}
