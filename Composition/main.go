package main

import "fmt"

func main() {
	type Person struct {
		name string
		age  int
	}
	type Employee struct {
		person Person
		sal    int
	}

	employee := Employee{
		person: Person{name: "Thapaa", age: 32},
		sal:    1000,
	}
	fmt.Printf("%#v\n", employee)
	fmt.Printf("Name:%s\nAge:%d\nSalary:%d\n", employee.person.name, employee.person.age, employee.sal)

}
