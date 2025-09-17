package main

import (
	"fmt"
	"strings"
)

func main() {
	data := "apple,orange, banana"
	parts := strings.Split(data, ",")
	count := strings.Count(data, "apple")
	fmt.Println("the separated values are", parts)
	fmt.Println("the count of apple is", count)

	c1 := "hello"
	c2 := "hi"
	jot := strings.Join([]string{c1, "kumar", c2}, " ")
	fmt.Println("the game is over", jot)
}
