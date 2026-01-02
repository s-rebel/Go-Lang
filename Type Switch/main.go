package main

import "fmt"

func printType(val interface{}) {
	switch v := val.(type) {
	case int:
		fmt.Println("int:", v)
	case string:
		fmt.Println("string:", v)
	case bool:
		fmt.Println("bool:", v)
	default:
		fmt.Println("unknown:", v)
	}
}
func main() {
	printType(3)
	printType("Thapaa")
	printType(true)
	printType(false)
	printType(3.1432)
}
