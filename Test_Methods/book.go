package main

import "fmt"

type book struct {
	title string
	price int
}

func (b book) print() {
	fmt.Printf("Name:%s----Price:%d\n", b.title, b.price)
}
