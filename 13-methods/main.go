package main

import "fmt"

func main() {
	user := User{"Goru", "sameer@go.dev", true, 22}
	user.GetStatus()

	// Copy of struct
	user.UpdateEmail()
	fmt.Println("Email:", user.Email)

	// Pointer reference of struct
	user.UpdateEmailPro()
	fmt.Println("Email:", user.Email)
}

type User struct {
	Name   string
	Email  string
	Status bool
	Age    int
}

func (u User) GetStatus() {
	fmt.Println("Status:", u.Status)
}

func (u User) UpdateEmail() {
	u.Email = "test@go.dev"
	// This will not update the email because it uses the copy of User struct
}

func (u *User) UpdateEmailPro() {
	u.Email = "pro@go.dev"
	// This will update the email because it uses the pointer reference of User struct
}


// & is used to get the address of a value
// * is used to declare a pointer type AND also dereference a pointer
