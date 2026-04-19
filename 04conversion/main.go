package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {

	fmt.Println("Welcome to Home Page")
	fmt.Println("Please rate our service between 1 to 5")

	// reader := bufio.NewReader(os.Stdin)
	// input, _ := reader.ReadString('\n')

	// // //// fmt.Println("Thanks for rating, ", input)

	// numRating, err := strconv.ParseFloat(strings.TrimSpace(input), 64)

	// if err != nil {
	// 	fmt.Println("Error: ", err)
	// } else {
	// 	if numRating >= 5 {
	// 		numRating = 5
	// 		fmt.Println("You have given the maximum rating")
	// 	} else if numRating <= 5 && numRating >= 1 {
	// 		numRating = numRating + 1
	// 		// fmt.Println("You have given the rating: ", numRating)
	// 	}
	// 	fmt.Println("Thank you for your rating! Your rating is: ", numRating)
	// }

	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		fmt.Printf("An error occurred: %v", err)
	} else {
		fmt.Println("Thank you rating, ", input)

		// numRating, err := strconv.ParseFloat(strings.TrimSpace(input), 64)
		numRating, err := strconv.ParseInt(strings.TrimSpace(input), 10, 64)
		// numRating, err := strconv.Atoi(strings.TrimSpace(input))
		if err != nil {
			fmt.Println("Error parsing rating: ", err)
		} else {
			fmt.Printf("Type is %T \n", numRating)
			fmt.Println("Your rating is: ", numRating+1)
		}

	}

}
