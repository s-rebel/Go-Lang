package main

import (
	"fmt"
	"math"
)

func main() {
	var x float64 = 17

	var result = math.Sqrt(x)
	fmt.Println("SquareRoot=", result)
	var round = math.Round(result)
	fmt.Println("Round=", round)
	var ceil = math.Ceil(x)
	fmt.Println("Ceil=", ceil)
}
