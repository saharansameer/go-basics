package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("Welcome to our popcorn app \n Please rate our popcorn between 1 to 5")

	reader := bufio.NewReader((os.Stdin))

	input, _ := reader.ReadString('\n')

	fmt.Println("Thanks for your rating,", input)

	numRating, err := strconv.ParseInt(strings.TrimSpace(input), 0, 8)

	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Printf("Type of rating %T", numRating)
	}
}