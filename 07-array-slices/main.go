package main

import (
	"fmt"
	"sort"
)

func main() {
	fmt.Println("Welcome to Arrays")

	// array
	var fruits [2]string
	fruits[0] = "apple"
	fruits[1] = "mango"
	// fmt.Println(fruits)

	// slices
	var numbers = []int{1,2,3}
	// fmt.Println(numbers)
	numbers = append(numbers, 5)
	// fmt.Println(numbers)


	highScores := make([]int, 4) // Cleaner approach-> highScores := []int{198, 145, 201, 178}

	highScores[0] = 198
	highScores[1] = 145
	highScores[2] = 201
	highScores[3] = 178

	// fmt.Println(highScores)
	// fmt.Println(sort.IntsAreSorted(highScores))

	sort.Ints(highScores)

	// fmt.Println(highScores)
	// fmt.Println(sort.IntsAreSorted(highScores))

	// remove value from slices
	var courses = []string{"ts", "js", "py", "ruby"}
	fmt.Println(courses)

	index := 1

	courses = append(courses[:index], courses[index+1:]...)

	fmt.Println(courses)

	
}

// MORE ABOUT make()
func moreAboutMake() {
	// make([]Type, length, capacity)

	scores := make([]int, 2, 5)
	// Length: 2, Capacity: 5
	// Creates: [0, 0] with room for 3 more

	fmt.Println(len(scores))  // prints length-> 2
	fmt.Println(cap(scores))  // prints capacity-> 5

	// method 1
	scores[0] = 100  // ✓ Works
	scores[1] = 200  // ✓ Works
	scores[2] = 300  // ✗ Panic, Beyond length

	// method 2
	scores = append(scores, 300)  // ✓ Works, uses pre-allocated space
	scores = append(scores, 400)
	scores = append(scores, 500)

	fmt.Println(scores) // [100, 200, 300, 400, 500]

}