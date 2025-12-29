package main

import (
	"fmt"
	"time"
)

func main() {
    // Without goroutines - runs one after another
    sayHello()
    sayWorld()
    
	fmt.Println("----------")

    // With goroutines - runs at the same time
    go sayHello()
    go sayWorld()
    
    time.Sleep(500 * time.Millisecond) // Wait for goroutines to finish
}

func sayHello() {
    for i := 1; i <= 3; i++ {
        fmt.Println("Hello", i)
        time.Sleep(100 * time.Millisecond)
    }
}

func sayWorld() {
    for i := 1; i <= 3; i++ {
        fmt.Println("World", i)
        time.Sleep(100 * time.Millisecond)
    }
}