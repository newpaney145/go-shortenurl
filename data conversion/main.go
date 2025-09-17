package main

import (
	"fmt"
	"strconv"
)

func main() {
	var num int = 2
	var data float64 = float64(num)
	data = data + 1.23
	fmt.Println("the integer data is", num)
	fmt.Printf("the type of data is %T\n", data)
	fmt.Println("the float of integer data is ", data)
	value := 123
	//for integer to alpahbet i.e itoa we use stringconv
	str := strconv.Itoa(value)
	fmt.Printf("the type of it is %T\n", str)

	number_string := "123"
	number_int, see := strconv.Atoi(number_string)
	fmt.Printf("The type of data is %T\n", number_int)
	fmt.Printf("whats the first %s, whats the second %s", number_int, see)

}
