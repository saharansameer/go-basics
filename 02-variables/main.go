package main

import "fmt"

const MyName string = "sameersaharan" // public

func main() {
	var username string = "gorudon"

	fmt.Println(username)
	fmt.Printf("%T", username)

	var isActive bool = false
	fmt.Println(isActive)
	fmt.Printf("%T", isActive)

	var smallVal uint8 = 255
	var medVal uint16 = 9999
	var largeVal uint32 = 999999999
	var xlVal uint64 = 9999999999999999999
	var globalVal int = -1

	var smallFloat float32 = 255.455332

	const isNice bool = false

}
