package main

import "fmt"

func main() {
	fmt.Println("Welcome to Struct in Golang")

	user1 := User{"Navin", "admin@go.dev", 25, true}
	// fmt.Println("User Details: ", user1)
	// fmt.Printf("User Details: %+v\n", user1)
	fmt.Printf("Name is %v and Email is %v\n", user1.Name, user1.Email)

}

type User struct {
	Name   string
	Email  string
	Age    int
	Status bool
}
