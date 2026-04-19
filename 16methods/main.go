package main

import "fmt"

func main() {
	fmt.Println("Welcome to Method means Function in Golang")

	userDetail := User{
		Name:   "JohnDoe",
		Email:  "johndoe@go.dev",
		Age:    35,
		Status: true,
	}
	// fmt.Println(userDetail)
	// fmt.Printf("Name is %v and Email is %v and Status is %v", userDetail.Name, userDetail.Email, userDetail.Status)
	// fmt.Printf("userDetails %+v\n", userDetail)

	// Examples
	user1 := User{"Navin", "admin@go.dev", 25, true}
	// fmt.Println(user1)
	// User1 Status Checking
	user1.GetStatus()

	// Examples
	// UserDetails Email check
	userDetail.GetUserEMail()
	userDetail.SetUserMail()
}

type User struct {
	Name   string
	Email  string
	Age    int
	Status bool
}

func (u User) GetStatus() {
	fmt.Println("user1 is active: ", u.Status)
}

func (u User) GetUserEMail() {
	fmt.Println("userDetails Email: ", u.Email)
}

func (u User) SetUserMail() {
	u.Email = "userset@go.dev"
	fmt.Println("Email of this user is: ", u.Email)
}
