package main

import "fmt"

func main() {
	force := 2.5
	speed := 100
	speed = int(force * float64(speed))
	fmt.Println(force, float64(force), speed)
}
