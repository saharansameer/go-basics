package main

import "fmt"

func main() {
	fmt.Println("Structs in golang")

	user := User{"Goru", "goru@mail.com", true, 22}

	fmt.Println(user)
	fmt.Printf("User Details: %+v", user)
	fmt.Printf("User's name is %v", user.Name)
	
}

type User struct {
	Name string
	Email string
	Status bool
	Age uint
}