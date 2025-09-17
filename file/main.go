package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	// file, err := os.Create("example.txt")
	// if err != nil {
	// 	fmt.Println("Error while creating file", err)
	// }

	// defer file.Close()

	// content := "hello this is human"
	// _, err = io.WriteString(file, content)
	// // fmt.Println("Number of bytes written", byting)
	// if err != nil {
	// 	fmt.Println("Error while writing to file", err)
	// }

	// fmt.Println("File created successfully")

	file, _ := os.Open("example.txt")
	file2, err := os.Open("example2.txt")
	fmt.Println("found the file", file)
	if err != nil {
		fmt.Println("There is some issue with file", err)
	}

	defer file.Close()
	defer file2.Close()
	content, err := os.ReadFile("example2.txt")
	fmt.Println("what sort of answer in content", content)
	if err != nil {
		fmt.Println("There is some issue with file", err)
	}
	fmt.Println("Found file", file2)
	fmt.Println("Content of file", string(content))
	buffering := make([]byte, 1024)
	// _, err = file.Read(buffering)
	// if err != nil {
	// 	fmt.Println("There is some issue with reading file", err)
	// }

	for {
		n, err := file.Read(buffering)
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Println("There is some issue with reading file", err)
			return
		}
		fmt.Println("Number of bytes read", n)
		fmt.Println("Expose the bytes", buffering)
		fmt.Println("Content of file", string(buffering[:n]))
	}

}
