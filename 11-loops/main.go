package main

import "fmt"

func main() {
	fmt.Println("Loops in golang")

	days := []string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"}

	fmt.Println(days)
	/* 
	days = append(days[2:5], days[6:]...)
	fmt.Println(days) 
	*/

	// classic for loop
	for d:=0; d<len(days); d++ {
		// fmt.Println(days[d])
	} 

	// newer for loop
	for i := range days {
		fmt.Println(days[i])
	}

	// for each loop
	for _, val := range days {
		fmt.Printf("Value: %v \n", val)
	}

	// while loop
	num := 1
	for num < 10 {

		if num == 2 {
			goto letsee
		}

		fmt.Printf("Num is %v \n", num)
		num ++ // num += 1 also works
		
	}

	// goto statement
	letsee:
		fmt.Println("Jumped to statement.")
}