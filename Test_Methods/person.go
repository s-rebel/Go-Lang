package main

import "fmt"

type person struct {
	name string
	age  int
}

func (p person) print() {
	fmt.Printf("Name:%s ----> Age:%d\n", p.name, p.age)
}
