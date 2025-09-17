//creating a json out of struct

package main

import (
	"encoding/json"
	"fmt"
)

type person struct {
	Title        string `json:"title"`
	Is_published bool   `json:"is_published"`
	Words        int    `json:"words"`
}

func main() {
	golang := person{
		Title: "golang", Is_published: true, Words: 1000}
	fmt.Println((golang))
	fmt.Printf("%T\n", golang)
	jsonData, err := json.Marshal(golang)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(string(jsonData))
	println("the json response is ", jsonData)

	//unmarshal the data
	var persondata person
	err = json.Unmarshal(jsonData, &persondata)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("The output is ", persondata)
}
