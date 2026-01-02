package main

func main() {
	maths := book{
		title: "Math 1",
		price: 100,
	}
	// maths.printBooks()
	maths.print()

	baga := person{
		name: "Bageshawar",
		age:  26,
	}
	// baga.printInfo()
	baga.print()

	rubik := puzzle{
		title: "Rubiks",
		price: 20,
	}
	rubik.print()
	// var h huge
	// for i := 0; i < 10; i++ {
	// 	h.addr()
	// }

	// var store list
	// store = append(store, &maths)

	var items list
	items = append(items, &maths, baga, rubik)

	// items.print()
	var p printer
	p = &maths
	p = baga
	p = rubik
	p.print()
}
