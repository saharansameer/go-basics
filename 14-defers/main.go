package main

import "fmt"

func main() {
	// defer executes with LIFO principle

	defer fmt.Println("Hello Defers")
	defer fmt.Println("One")
	defer fmt.Println("Two")
	defer fmt.Println("Three")

	fmt.Println("Hello Golang")
 
	myDefers()
	
}

func myDefers() {
	for i := range 5 {
		defer fmt.Println(i)
	}
}

