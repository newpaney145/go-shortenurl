package main

import "fmt"

func main() {
	fmt.Println("hey share me your best day")
	var day int
	fmt.Scan(&day)

	// day := 3

	switch day {
	case 1:
		fmt.Println("monday")
	case 2:
		fmt.Println("Tuesday")
	case 3:
		fmt.Println("wednesday")
	default:
		fmt.Println("unknown day")
	}

	temperature := 20
	switch {
	case temperature < 0:
		fmt.Println("freezing")

	case temperature >= 10 && temperature < 20:
		fmt.Println("cool")
	case temperature >= 20 && temperature < 30:
		fmt.Println("Warm")
	default:
		fmt.Println("Hot")
	}
}
