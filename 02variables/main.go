package main

import (
	"fmt"
)

const LoginToken string = "LoginTokens12345" // First Letter capital means this variable is exported and can be used in other packages as well. If it is small letter then it is unexported and can only be used in the same package.

var jwtToken = "jwtTokens12345"

func main() {
	fmt.Println("Hello, Variables in Go!")

	//var count int = 5	// Declaration Type 1
	// count := 5 // Declaration Type 2

	// var username string = "JohnDoe"
	// fmt.Println(username)
	// fmt.Printf("Variable type is :- %T \n", username)

	// var isLoggedIn bool = true
	// fmt.Println(isLoggedIn)
	// fmt.Printf("Variable type is :- %T \n", isLoggedIn)

	// var userAge int = 30
	// fmt.Println(userAge)
	// fmt.Printf("Variable type is :- %T \n", userAge)

	// var userInt uint16 = 256
	// fmt.Println(userInt)
	// fmt.Printf("Variable type is :- %T \n", userInt)

	// // // var userFloat float32 = 786.1454865542485
	// var userFloat float64 = 786.145486554248578945
	// fmt.Println(userFloat)
	// fmt.Printf("Variable type is :- %T \n", userFloat)

	// ////  default values and some aliases // //
	// var defaultInt int
	// var defaultString string
	// var defaultBool bool
	// fmt.Println("Default int value is :- ", defaultInt)
	// fmt.Println("Default string value is :- ", defaultString)
	// fmt.Println("Default bool value is :- ", defaultBool)

	// //// type aliases
	// var aliasInt rune = 'a'
	// fmt.Println(aliasInt)
	// fmt.Printf("Find this type is :- %T \n", aliasInt)
	// var aliasByte byte = 255
	// fmt.Println(aliasByte)
	// fmt.Printf("Variable type is :- %T \n", aliasByte)

	// //// implicit type declaration
	// var implicitInt = 42
	// fmt.Println(implicitInt)
	// fmt.Printf("Variable type is :- %T \n", implicitInt)
	// var implicitString = "Hello, Go!"
	// fmt.Println(implicitString)
	// fmt.Printf("Variable type is :- %T \n", implicitString)
	// var implicitBool = false
	// fmt.Println(implicitBool)
	// fmt.Printf("Variable type is :- %T \n", implicitBool)

	// //// no var style
	// name := "Alice"
	// age := 25
	// isStudent := true
	// fmt.Println(name, age, isStudent)
	// fmt.Printf("Variable types are :- %T, %T, %T \n", name, age, isStudent)

	// numberOfUser := 300000.0
	// fmt.Println(numberOfUser)
	// fmt.Printf("Variable type is :- %T \n", numberOfUser)

	fmt.Println(LoginToken)
	// fmt.Printf("Variable type is :- %T \n", LoginToken)
	jwtToken := "newjdskfj12345"

	// jwtToken = "hdsjfhk12345"
	fmt.Println(jwtToken)

	var website = "nain"
	website = "nain.com"
	fmt.Printf("website Type :- %T \n", website)
	fmt.Println(website)

}
