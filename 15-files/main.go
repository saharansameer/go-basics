package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	fmt.Println("File System in Golang")

	reader := bufio.NewReader(os.Stdin)

	// File Name with extenstion and fullpath
	fmt.Print("Enter file name: ")
	fileName, err := reader.ReadString('\n')
	checkNilErr(err)
	fileName = strings.TrimSpace(fileName)

	// File Content
	fmt.Println("Enter file content: ")
	fileContent, err := reader.ReadString('\n')
	checkNilErr(err)

	// Create File
	file, err := os.Create(fileName)
	if err != nil {
		panic(err)
	}

	// Write File
	length, err := io.WriteString(file, fileContent)
	if err != nil {
		panic(err)
	}
	fmt.Println("Length:", length)
	file.Close()

	// Read File
	readFile(fileName)
}

// Read File Function
func readFile(filename string) {
	contentBytes, err := os.ReadFile(filename)

	checkNilErr(err)

	fmt.Println("Bytes:", string(contentBytes))
}

// Error Handler
func checkNilErr(err error) {
	if err != nil {
		panic(err)
	}
}