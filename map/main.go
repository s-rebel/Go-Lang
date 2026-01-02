package main

import "fmt"

func main() {
	dict := map[string]string{
		"x": "A",
		"y": "B",
		"z": "C",
	}
	fmt.Println(dict)
	s, d := dict["S"]
	fmt.Println(s, d)

	dict1 := make(map[string]string)
	for k, v := range dict {
		dict1[k] = v
	}
	delete(dict1, "z")
	dict = nil
	dict["Q"] = "W"
	fmt.Println(dict)
	dict1["D"] = "T"
	fmt.Println(dict1)
	fmt.Println(dict)

}
