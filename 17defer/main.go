package main

import "fmt"

func main() {
	fmt.Println("Welcome to Defer in Golang")

	defer fmt.Println("Two")
	defer fmt.Println("Three")
	defer fmt.Println("One")
	fmt.Println("Hello")
	myDefer()
}

func myDefer() {
	//var count int = 5	// Declaration
	count := 5 // Declaration
	// fmt.Printf("Type is \n %T : %v", count, count)
	for i := 0; i < count; i++ {
		defer fmt.Print(i, "\n")
		// fmt.Print(i, "\n")
	}
}
