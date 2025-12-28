package main

import "fmt"

func main() {
	greeter()

	result := addNumbers(5, 7)
	fmt.Println("Result:", result)

	resultPro := addNumbersPro(1,2,3,4,5)
	fmt.Println("Result Pro:", resultPro)
}

func greeter() {
	fmt.Printf("Hello Golang \n")
}

func addNumbers(valOne int, valTwo int) int {
	return valOne + valTwo
}

func addNumbersPro(values ...int) int {
	total := 0
	for _,val := range values {
		total += val
	}
	return total
}