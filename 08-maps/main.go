package main

import "fmt"

// Check 07-array-slices/main.go to know more about `make()`

func main() {
	fmt.Println("Maps in golang")

	languages := make(map[string]string)
	// languages := map[string]string{}
	// both of these works same

	languages["JS"] = "JavaScript"
	languages["TS"] = "TypeScript"
	languages["PY"] = "Python"
	languages["GO"] = "Golang"

	fmt.Println(languages)
	fmt.Println(languages["JS"])

	delete(languages, "GO")

	fmt.Println(languages)

	// loop
	for key, value := range languages {
		fmt.Printf("Key: %v, Value: %v \n", key, value)
	}
	
}

