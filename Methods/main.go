package main

func main() {
	Person1 := person{
		name: "Thapaa",
		age:  32,
	}
	Person2 := person{
		name: "Baga",
		age:  27,
	}

	Book := book{
		name:  "Sapiens",
		price: 1000,
	}
	// book.show(Book)
	// person.show(Person1)
	// person.show(Person2)
	Book.discount(2)
	Book.show()
	Person1.show()
	Person2.show()

}
