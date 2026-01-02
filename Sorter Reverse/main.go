package main

import (
	"fmt"
	"sort"
)

func main() {
	nums := []int{3, 5, 1, 4, 2}

	// sort.IntSlice implements sort.Interface for []int
	// Wrap it in sort.Reverse to sort in descending order
	// sort.Sort(sort.Reverse(sort.IntSlice(nums)))
	sort.Sort(sort.Reverse(sort.IntSlice(nums)))

	fmt.Println(nums) // Output: [5 4 3 2 1]
}
