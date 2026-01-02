package main

import (
	"encoding/json"
	"fmt"
)

type permission map[string]bool
type user struct {
	Name       string     `json:"username"`
	Pwd        string     `json:"-"`
	Permission permission `json:"perm,omitempty"`
}

func main() {
	users := []user{
		{Name: "X", Pwd: "Q", Permission: nil},
		{Name: "Y", Pwd: "W", Permission: permission{"admin": true}},
		{Name: "Z", Pwd: "E", Permission: permission{"write": true}},
	}
	out, err := json.Marshal(users)
	if err != nil {
		fmt.Print("Error")
		return
	}
	fmt.Println(string(out))
}
