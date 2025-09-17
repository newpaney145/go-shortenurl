package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
)

type Todo struct {
	UserID    int    `json: userid`
	ID        int    `json: id`
	Title     string `json: title`
	Completed bool   `json: completed`
}

func main() {
	fmt.Println("welcome to the world")

	jsondata, err := http.Get("https://jsonplaceholder.typicode.com/todos/1")

	if err != nil {
		fmt.Println("there is some error with fetching", err)
		return
	}

	defer jsondata.Body.Close()
	fmt.Printf("the type of data is %T\n", jsondata)

	data, err := ioutil.ReadAll(jsondata.Body)

	fmt.Println("the data is", string(data))

	var add Todo
	err = json.Unmarshal(data, &add)
	if err != nil {
		fmt.Println("There is something error with marshalling", err)

	}

	fmt.Println("the data is", add)

	// push data to new url
	url := "https://webhook.site/6f9f1be3-bc73-494e-9152-d776423204fb"
	fmt.Println("the url is", url)

	// convert stuct data to json
	bytedata, err := json.Marshal(add)

	fmt.Println("the data is", (bytedata))
	fmt.Println(bytes.NewBuffer(bytedata))
	output, err := http.Post(url, "application/json", bytes.NewBuffer(bytedata))

	if err != nil {
		fmt.Println("there is some error with posting", err)
		return
	}

	defer output.Body.Close()

	outputdata, err := ioutil.ReadAll(output.Body)

	if err != nil {
		fmt.Println("there is some error with reading", err)
		return
	}

	fmt.Println("the data is", string(outputdata))

}
