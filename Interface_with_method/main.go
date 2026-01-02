package main

import "fmt"

type Animal interface {
	Speak() string // Exported method
}

type Dog struct {
	Name string
}

// Exported Speak method (uppercase)
func (d Dog) Speak() string {
	return "My name is " + d.Name
}

// Exported Bark method (uppercase)
func (d Dog) Bark() string {
	return d.Name + " is barking"
}

func main() {
	var a Animal = Dog{Name: "Tommy"}
	fmt.Println(a.Speak())

	if dog, ok := a.(Dog); ok {
		fmt.Println(dog.Bark()) // Can call Bark because method is exported
	}
}
