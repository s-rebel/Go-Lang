package main

import "fmt"

type Engine struct {
	power int
}

func (e Engine) start() {
	fmt.Println("Engine started successfully....")
}

type Car struct {
	Engine // Anonymous field – promotes Engine's methods
	model  string
}

func (c Car) callCar() {
	fmt.Println("Calling from car.....")
}
func main() {
	c := Car{Engine: Engine{power: 120}, model: "XUV"}
	c.start() // Promoted method from Engine
	c.callCar()
}
