package main

import "fmt"

func main() {
	str := "abxyu👌"

	bytes := []byte(str)
	fmt.Println(bytes)
	bytes[0] = 'N'
	bytes[1] = 'o'
	fmt.Printf("%s\n", bytes)
	fmt.Printf("%s\n", str)

}
