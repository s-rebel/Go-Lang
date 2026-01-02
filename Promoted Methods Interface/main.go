package main

import "fmt"

type Speaker interface {
	Speak()
}
type Animal struct{}

func (a Animal) Speak() {
	fmt.Println("From Animal struct")
}

type Dog struct {
	Animal
	Name string
}

func main() {
	var s Speaker = Dog{Animal: Animal{}, Name: "Tommy"}
	s.Speak()
}
