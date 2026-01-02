package main

import "fmt"

func main() {
	var arr1 = [3]int{1, 2, 3}
	arr2 := [4]int{4, 5, 6, 7}
	var arr3 = [...]int{1, 2, 3}
	arr4 := [...]int{4, 5, 6, 7}

	var arr5 = [3]int{1, 2}
	var cars = [2]string{"Tesla"}
	var arr6 = [5]int{1: 20, 3: 50} // Initialize the specific elements
	fmt.Print(arr1)
	fmt.Print(arr2)
	fmt.Print(arr3)
	fmt.Print(arr4)
	fmt.Print(arr5)
	fmt.Print(cars)
	fmt.Print(arr6)

	fmt.Println(cars[0]) // Access the elements by using the indexing
	arr5[0] = 777
	fmt.Println(arr5)      // Modify the element of an array
	fmt.Println(len(arr5)) // Array length
}
