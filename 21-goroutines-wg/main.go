package main

import (
	"fmt"
	"net/http"
	"sync"
)

var wg sync.WaitGroup
var urls []string

func main() {
	fmt.Println("Goroutines")

	wg.Add(4) // start 4 goroutines

	go fetchURL("https://google.com")
	go fetchURL("https://hashnode.com")
	go fetchURL("https://github.com")
	go fetchURL("https://go.dev")

	wg.Wait() // wait until all goroutines finished

	fmt.Println(urls)
} 

func fetchURL(url string) {
	defer wg.Done() // tells WG wer're done when function exits

	res, _ := http.Get(url)

	urls = append(urls, url)

	fmt.Printf("%d - %s \n", res.StatusCode, url)
}
