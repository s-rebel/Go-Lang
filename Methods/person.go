package main

import "fmt"

type person struct {
	name string
	age  int
}

func (p person) show() {
	fmt.Println(p)
}
