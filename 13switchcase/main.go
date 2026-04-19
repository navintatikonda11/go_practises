package main

import (
	"fmt"
	"math/rand"
)

func main() {
	fmt.Println("Welcome to Switch Case in Golang")

	// ////rand.Seed(time.Now().UnixNano()) // This is outdated

	// // If you specifically want repeatable output (same dice every run), then do this instead:
	// rand := rand.New(rand.NewSource(1))

	// // Go now automatically seeds randomness for you, so you can just do this:
	diceNumber := rand.Intn(6) + 1

	switch diceNumber {
	case 1:
		fmt.Println("Dice number is 1")
	case 2:
		fmt.Println("Dice number is 2")
		fallthrough // This will execute the next case as well, even if it doesn't match
	case 3:
		fmt.Println("Dice number is 3")
	case 4:
		fmt.Println("Dice number is 4")
		fallthrough // This will execute the next case as well, even if it doesn't match
	case 5:
		fmt.Println("Dice number is 5")
	case 6:
		fmt.Println("Dice number is 6")
	default:
		fmt.Println("Invalid dice number")
	}

	// fmt.Println("Value of diceNumber is: ", diceNumber)

}
