package main

import "fmt"

type Person struct {
	FirstName string
	LastName  string
	Age       int
	Home      Address
}

type Address struct {
	City    string
	Country string
}

func main() {
	// var dipendra Person
	// dipendra.FirstName = "dipendar"
	// dipendra.LastName = "pandey"
	// dipendra.Age = 100
	// fmt.Println("the hero here is", dipendra)

	// sagar := Person{"sagar", "Neupane", 15}
	// fmt.Println("the output is ", sagar)

	// bibek := Person{FirstName: "bibek", LastName: "neop", Age: 15}
	// fmt.Println("the output is", bibek)

	// we can instance using New keyword as well as such new(datatype_name)

	Employee := Person{FirstName: "sagar", LastName: "Neupane", Age: 15, Home: Address{City: "Butwal", Country: "Nepal"}}
	fmt.Println("the employee details is", Employee)
	fmt.Println("the city is", Employee.Home.City)
}
