package main

import "fmt"

func main() {
	fmt.Println("Welcome to pointers")

	// var ptr *int
	// fmt.Println("Value of pointer", ptr)

	number := 75

	var ptr = &number

	fmt.Println(ptr)
	fmt.Println(*ptr)
}

// & is used to get the address of a value
// * is used to declare a pointer type AND also dereference a pointer