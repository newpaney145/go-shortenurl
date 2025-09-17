package main

import "fmt"

func main() {
	x := 4
	if x > 5 {
		fmt.Println(("x is greater than 5"))

	} else {
		fmt.Println("x is less than 5 ")
	}

	z := 11
	if z > 10 {
		fmt.Println("z is greater than 10")
	} else if z > 5 {
		fmt.Println("z is greater than 5 but less than 10")
	} else {
		fmt.Println("z is smaller than 5")
	}

	y := 10
	if x > 5 && (y > 5 || z < 43) {
		fmt.Println("hey how are you?")
	} else {
		fmt.Println("learn programming with Hello world")
	}
}
