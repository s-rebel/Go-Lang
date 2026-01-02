package main

import "fmt"

type book struct {
	name  string
	price int
}

func (b *book) show() {
	fmt.Println(b)
}

func (b *book) discount(ratio int) {
	b.price *= (1 - ratio)
}
