package main

import "fmt"

func main() {
	fmt.Println("Welcome to Arrays in Golang!")

	// Example 1
	var fruits [4]string

	fruits[0] = "Apple"
	fruits[1] = "Mango"
	fruits[2] = "Banana"
	fruits[3] = "Grapes"

	fmt.Println("Fruits are: ", fruits)
	fmt.Println("Fruits are: ", len(fruits))

	// Example 2
	var veg = [3]string{"Potato", "Tomato", "Brinjal"}
	fmt.Println("Vegetables are: ", veg)
	fmt.Println("Vegetables are: ", len(veg))
}
