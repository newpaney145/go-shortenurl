package main

import "fmt"

func modifyValueByReference(num *int) {
	*num = *num * 4
	fmt.Println("the total value is", *num)

}

func main() {
	// var num string
	num := "helloworld"
	// var ptr *string
	// pointer data type should be based on the variable value its going to point at.
	ptr := &num

	fmt.Println("the given value is", num)
	fmt.Println("the address of num variable is", ptr)
	fmt.Println("data contains within pointer is", *ptr)

	var test *int
	if test == nil {
		fmt.Println("Pointer is not assigned")
	}

	value := 10
	modifyValueByReference(&value)
}
