package main

import (
	"fmt"
	"math/rand/v2" // Import the v2 package
)

func main() {
	// 1. Create a new PCG source with two uint64 seeds
	// In v2, seeding is more robust.

	// pcg := rand.NewPCG(rand.Uint64(), rand.Uint64())
	// r := rand.New(pcg)
	pcg := rand.NewPCG(100, 200)
	r := rand.New(pcg)

	guess := 10

	// 2. Note the change from 'Intn' to 'IntN' (capital N)
	for n := 0; n != guess; {
		n = r.IntN(guess + 1)
		fmt.Printf("%d ", n)
	}
	fmt.Println()
}
