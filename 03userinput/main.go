package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {

	welcomeMessage := "Hello, UserInput in Go!"
	fmt.Println(welcomeMessage)

	/*
		reader := bufio.NewReader(os.Stdin)
		fmt.Println("Enter the rating for Pizzaa :- ")

		// comma ok // comma error handling

		input, _ := reader.ReadString('\n')
		fmt.Println("Thank you rating, ", input)
		fmt.Printf("Type of this is %T \n ", input)
	*/

	// reader := bufio.NewReader(os.Stdin)
	// fmt.Println("Enter the rating for Pizaa :- ")

	// input, err := reader.ReadString('\n')
	// if err != nil {
	// 	// //// fmt.Println("An error occurred while reading input. Please try again", err)
	// 	fmt.Printf("An error occurred: %v", err)
	// }
	// fmt.Println("Thank you rating, ", input)
	// fmt.Printf("Type of this is %T \n ", input)

	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		fmt.Printf("An error occurred: %v", err)
	} else {
		fmt.Println("Thank you rating, ", input)
	}

}
