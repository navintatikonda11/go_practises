package main

import "fmt"

func main() {
	fmt.Println("Welcome to Function in Golang")
	greeting()

	result := adder(3, 5)
	fmt.Println("Result is:", result)

	proRes := proAdder(11, 2, 9) // Single intiger
	fmt.Println("Pro Result is: ", proRes)

	// proRes, _ := proAdder(11, 2, 9)	// ignore if you second parameter
	proResTw, myMessage := proAdderTwo(11, 2, 9) // Set second parameter
	fmt.Println("Pro Result is: ", proResTw)
	fmt.Println("Pro Message is: ", myMessage)

}

func adder(valOne int, valTwo int) int {
	return valOne + valTwo
}

func proAdder(values ...int) int { // Single intiger
	total := 0

	for _, val := range values {
		total += val
	}
	return total // Single intiger
}

func proAdderTwo(values ...int) (int, string) {
	// func proAdder(values ...int) int {	// Single intiger
	total := 0

	for _, val := range values {
		total += val
	}
	// return total	// Single intiger
	return total, "Optins succesfully!"
}

func greeting() {
	fmt.Println("Welcome from Greeting")
}
