package main

import "fmt"

func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("denominator must not be zero")
	}
	return a / b, nil
	// return div
}

func main() {
	fmt.Println(("error handling in the function"))
	ans, err := divide(10, 0)
	// blank identifier represented by _ which means discard values returned by function
	if err != nil {
		fmt.Println("error handling")
	}
	fmt.Println("the answer of division is", ans)
}
