package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("If-Else and switch case in golang")
	
	// if else
	score := 10
	var result string

	if score < 10 {
		result = "Less than 10"
	} else if score > 10 {
		result = "Greater than 10"
	} else {
		result = "Exact Match"
	}

	fmt.Println(result)

	// api - ifelse
	if data := 1; data != 0 {
		fmt.Println("Data fetched!!")
	} else {
		fmt.Println("Failed to get data")
	}

	// switch case
	nowSecond := time.Now().Second()

	switch nowSecond {
		case 10:
			fmt.Println("It's 10th second")
		case 20:
			fmt.Println("It's 20th second")
		case 30:
			fmt.Println("It's 30th second")
		case 40:
			fmt.Println("It's 40th second")
			fallthrough // this makes the next case run no matter what
		case 50:
			fmt.Println("It's 50th second")

		default:
			fmt.Println("Current second is:", nowSecond)
	}
}