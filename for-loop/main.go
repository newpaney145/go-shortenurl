package main

import "fmt"

func main() {
	for i := 0; i < 4; i++ {
		fmt.Println(i)
	}

	counter := 0
	for {
		fmt.Println("Infinite loop")
		counter++
		if counter == 3 {
			break

		}
	}

	numbers := []int{1, 2, 3, 4, 5}

	for index, value := range numbers {
		fmt.Printf("Index: %d, value: %d\n", index, value)
	}
}
