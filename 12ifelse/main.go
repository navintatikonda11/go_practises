package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	// fmt.Println("Welcome to If Else in Golang")

	// //// Example 1
	// Input from user
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Please enter count as per yours: ")

	// Read input of user
	input, _ := reader.ReadString('\n')

	// Convert input string to integer
	numConv, err := strconv.Atoi(strings.TrimSpace(input))
	if err != nil {
		fmt.Println("Error parsing input: ", err)
		return
	}

	loginCount := numConv
	var result string

	if loginCount < 10 {
		result = "Login Count is less than 10"
	} else if loginCount == 10 {
		result = "Login Count is equal to 10"
	} else {
		result = "Login Count is greater than 10"
	}
	fmt.Println(result)

	// //// Example 2
	// if numConv%2 == 0 {
	// if 9%2 == 0 {
	// 	fmt.Println("Number is even")
	// } else {
	// 	fmt.Println("Number is odd")
	// }

	// //// Example 3
	// if num := numConv; num < 10 {
	if num := 3; num < 10 {
		fmt.Println("Number is less than 10")
	} else {
		fmt.Println("Number is greater than or equal to 10")
	}

	// // Example 4 error handling scenario
	// if err != nil {

	// }

	switch {
	case loginCount < 10:
		result = "Login Count is less than 10"
	case loginCount == 10:
		result = "Login Count is equal to 10"
	default:
		result = "Login Count is greater than 10"
	}
	fmt.Println(result)

}
