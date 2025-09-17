package main

import (
	"fmt"
	"time"
)

func main() {
	currentTime := time.Now()
	dateTime := currentTime.Format("2006/01/02, Monday, 03:04:05 PM")
	// Above time is a default formatter time ("2006/01/02, Monday, 03:04:05 PM") for getting time format
	// currentTime = currentTime.Format("2006/01/02")
	fmt.Println("the current time is ", currentTime)
	fmt.Println("The time is", dateTime)
}
