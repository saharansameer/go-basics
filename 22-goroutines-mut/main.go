package main

import (
	"fmt"
	"sync"
)

var counter uint // global counter

func main() {
	wg := &sync.WaitGroup{}
	mut := &sync.Mutex{}

	wg.Add(3) // count of goroutines

	go increment(wg, mut) // goroutines executes immediately
	go increment(wg, mut)
	go increment(wg, mut)

	wg.Wait() // blocks main thread until all goroutines are done

	fmt.Printf("Counter: %d", counter) // prints counter after all goroutines are done
}

func increment(wg *sync.WaitGroup, mut *sync.Mutex) {
	defer wg.Done()
	for i:=0; i<1000; i++ {
		mut.Lock() // Line 34 to 45
		counter++
		mut.Unlock()
	}
}

/*
Output With Mutex: 3000  

Outputs Without Mutex: 
	2243 
	2712
	2877
*/

/*
Race condition occurs without mutex, which throws inconsistent output.
While using mutex, output remains consistent.
*/