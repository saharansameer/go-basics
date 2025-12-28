package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	fmt.Println("Welcome to user input")

	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Write:")

	input, _ := reader.ReadString('\n')
	
	fmt.Println("Your Input:", input)
}