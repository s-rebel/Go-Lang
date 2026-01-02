package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	var start, end int
	if args := os.Args[1:]; len(os.Args) == 3 {
		start, _ = strconv.Atoi(args[0])
		end, _ = strconv.Atoi(args[1])
	}

	if start == 0 || end == 0 {
		start, end = 'A', 'Z'
	}
	fmt.Printf("%s %s %s %s\n%s\n", "literal", "dec", "hex", "encoded", strings.Repeat("-", 50))
	for i := start; i <= end; i++ {
		fmt.Printf("%c ==> %[1]d ==> %[1]x ==> %x\n", i, string(i))
	}
}
