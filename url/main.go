package main

import (
	"fmt"
	"net/url"
)

func main() {
	fmt.Println("Learning url")
	myurl := "https://example.com:8080/path/to/resource?key1=value1&key2=value2"
	fmt.Printf("The type of url is : %T\n", myurl)
	parsedUrl, err := url.Parse(myurl)

	if err != nil {
		fmt.Println("Cant parse URL", myurl)
		return
	}
	parsedUrl.Scheme = "http"
	fmt.Printf("The type of parsed url is : %T\n", parsedUrl)
	fmt.Printf("The parsed url is :", parsedUrl)
	fmt.Println("Scheme: ", parsedUrl.Scheme)
	fmt.Println("Host: ", parsedUrl.Host)
	fmt.Println("path:", parsedUrl.Path)
	fmt.Println("Port:", parsedUrl.Port)
	// fmt.Println("Protocol:", parsedUrl.Protocol)
}
