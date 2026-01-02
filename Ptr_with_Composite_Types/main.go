package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println(">>>>>>>>>>>>> Arrays")
	arrays()

	fmt.Println(">>>>>>>>>>>>> Slices")
	slices()

	fmt.Println(">>>>>>>>>>>>> Maps")
	maps()

	fmt.Println(">>>>>>>>>>>>> Structs")
	structs()
}

func arrays() {
	nums := [...]int{1, 2, 3}
	increA(nums)
	increByPtr(&nums)
	fmt.Println(nums)
}

func increA(nums [3]int) {
	for i := range nums {
		nums[i]++
	}
}

func increByPtr(nums *[3]int) {
	for i := range nums {
		nums[i]++
	}
}

func slices() {
	dirs := []string{"up", "down", "left", "right"}
	up(dirs)
	fmt.Printf("Memory Address of slice:%p\n", &dirs)
}

func up(dirs []string) {
	fmt.Printf("Memory Address of slice in up:%p\n", &dirs)
	for i := range dirs {
		dirs[i] = strings.ToUpper(dirs[i])
	}
	fmt.Println(dirs)
}

func maps() {
	confused := map[string]int{"one": 2, "two": 2}
	fix(confused)
	fmt.Println(confused)
}

func fix(m map[string]int) {
	m["one"] = 1
	m["two"] = 2
	m["three"] = 3
}

type person struct {
	name string
	sal  int
}

func structs() {

	thapaa := person{name: "T", sal: 1000}
	addSal(thapaa)
	fmt.Println(thapaa.sal)
	addSalPtr(&thapaa)
	fmt.Println(thapaa.sal)
}

func addSal(p person) {
	p.sal++
}

func addSalPtr(p *person) {
	p.sal++
}
