package main

import (
	"encoding/json"
	"fmt"
	"log"
)

type Person struct {
	Name    string `json:"name"`
	Age     int    `json:"age"`
	Address string `json:"address"`
}

func main() {
	people := []Person{
		{Name: "A", Age: 20, Address: "Beed"},
		{Name: "B", Age: 40, Address: "Mumbai"},
		{Name: "C", Age: 30, Address: "Pune"},
	}
	p, err := json.MarshalIndent(people, "", "")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Marshalling the data:")
	fmt.Println(string(p))

	var decodep []Person
	err = json.Unmarshal(p, &decodep)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Unmarshalling the data:")
	for _, per := range decodep {
		fmt.Printf("Name:%s, Age:%d, Address:%s\n", per.Name, per.Age, per.Address)
	}
}
