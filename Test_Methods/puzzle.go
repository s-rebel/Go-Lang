package main

import "fmt"

type puzzle struct {
	title string
	price int
}

func (p puzzle) print() {
	fmt.Printf("Name:%s ----> Price:%d\n", p.title, p.price)
}
