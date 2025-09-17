package main

import "fmt"

func simpleFunction() {
	fmt.Println("simple function")
}

func add(a, b int) int {
	return a + b
}

func multiply(a, b int) int {
	mul := a * b
	return mul
}

func main() {
	fmt.Println("we are learning function in golang")
	simpleFunction()
	ans := add(3, 4)
	fmt.Println("add two number", ans)
	multi := multiply(3, 4)
	fmt.Println("here the multiplication value", multi)
}
