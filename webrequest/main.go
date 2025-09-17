package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
)

func main() {
	fmt.Println("learning web request service")

	response, err := http.Get("https://jsonplaceholder.typicode.com/todos/1")
	if err != nil {
		fmt.Println("error occured", err)
		return
	}
	defer response.Body.Close()
	fmt.Printf("Type of name is: %T\n", response)
	// fmt.Println("Response Body is ", response)
	data, err := ioutil.ReadAll(response.Body)

	if err != nil {
		fmt.Println("error occured", err)
		return
	}
	fmt.Println("whats the body looks like", data)
	fmt.Println("Response Body is ", string(data))
}
