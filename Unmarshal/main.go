package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
)

type user struct {
	Name       string          `json:"username"`
	Permission map[string]bool `json:"perm"`
}

func main() {
	var input []byte
	for in := bufio.NewScanner(os.Stdin); in.Scan(); {
		input = append(input, in.Bytes()...)
	}
	var users []user
	err := json.Unmarshal(input, &users)
	if err != nil {
		fmt.Println("Error")
		return
	}
	fmt.Println(users)
}

// PS D:\Desktop\GO> Get-Content .\users.json | go run .\print.go
