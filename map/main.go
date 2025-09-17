package main

import "fmt"

func main() {
	//name  mapped wiwth grade
	studentGrades := make(map[string]int)
	studentGrades["prince"] = 34
	studentGrades["sagar"] = 32

	fmt.Println("Marks of Bob", studentGrades["prince"])
	//delete key in map
	// delete(studentGrades, "prince")
	fmt.Println("marks of prince is", studentGrades["prince"])

	grades, exists := studentGrades["prince"]
	fmt.Println("Grade of david:", grades)
	fmt.Println("David exists", exists)

	for index, value := range studentGrades {
		fmt.Printf("key is %s and marks is %d\n", index, value)
	}

	// map with declaration
	person := map[string]int{
		"Alice":   90,
		"Bob":     85,
		"charlie": 60,
	}
	fmt.Println("this is a data in here", person)

	for index, value := range person {
		fmt.Printf("the person %s scored %d\n", index, value)
	}

}
