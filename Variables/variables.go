package main

import "fmt"

func main() {
	var x rune = 'a' // correct: single character (rune)
	fmt.Println(x)   // unicode of 'a' is 97

	var a = "Test"
	fmt.Println(a)

	var b, c int = 1, 2
	fmt.Println(b, c)

	var d = true
	fmt.Println(d)

	var e complex64
	fmt.Println(e)

	f := "banana"
	fmt.Println(f)
}
