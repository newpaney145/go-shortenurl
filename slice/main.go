package main

import "fmt"

func main() {
	numbers := []int{1, 3, 4, 5, 6, 7}
	numbers = append(numbers, 4, 5, 67, 8)
	fmt.Println("Numbers::", numbers)
	fmt.Println("The length of numbers", len(numbers))
}
