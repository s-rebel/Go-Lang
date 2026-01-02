package main

import "fmt"

type person struct {
	Name string
	Age  int
}

func (p person) String() string {
	return fmt.Sprintf("Person %s is age:%d\n", p.Name, p.Age)
}
func main() {
	p := person{Name: "Thapaa", Age: 22}
	// p.printDetails()
	fmt.Println(p)
}
