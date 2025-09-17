package main

import "fmt"

func main() {
	fmt.Println("we are learning array in golang")

	var name [5]string
	name[1] = "sagar"
	name[4] = "sushma"
	fmt.Println("Name of person is :", name)
	numbers := [5]int{1, 3, 4, 5, 6}
	fmt.Println("Number is:", numbers)

	fmt.Println("length of array is :", len(numbers))

	// lets work with slice array a concept with make function
	number := make([]int, 3, 5)
	test := append(number, 4)
	fmt.Println("the value is", test)
	fmt.Println("the total slice of it:", number)
	fmt.Println("the len numbers is", len(number))
	fmt.Println("the slice is", number)
	fmt.Println("Capacity number is", cap(number))

	array := [5]int{1, 3, 4, 5, 6}
	sliced := array[1:3]
	fmt.Println("the total slice of it is :", sliced)
}
