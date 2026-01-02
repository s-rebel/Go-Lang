package main

import "fmt"

func main() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Recovered from panic.........")
			panic("from Anonymous function")
		}
	}()
	panic("Something went wrong")
}
