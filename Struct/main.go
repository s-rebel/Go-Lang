package main

import (
	"encoding/json"
	"fmt"
)

type permission map[string]bool

type user struct {
	Name       string `json:"name"`
	permission `json:"perms,omitempty"`
}

func main() {
	users := []user{
		{"Thapaa", permission{"admin": true}},
		{"Baga", permission{}},
	}
	fmt.Println(users)

	data, err := json.Marshal(users)
	if err != nil {
		fmt.Println("Error")
		return
	}
	fmt.Println(string(data))
	var p []user
	err1 := json.Unmarshal(data, &p)
	if err1 != nil {
		fmt.Println("Error")
	}
	fmt.Println(p)
}
