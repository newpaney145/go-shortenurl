package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	fmt.Println("hey whats your name")
	// var name string
	// fmt.Scan(&name)
	// fmt.Println("hello, MR NAME:", name)
	reader := bufio.NewReader(os.Stdin)
	name, _ := reader.ReadString('\n')
	fmt.Println("hey this is ", name)
}
