package main

import (
	"fmt"
	"sort"
)

func main() {
	fmt.Println("Welcome to Slices in Golang!")

	// Example 1
	var fruits = []string{"Apple", "Mango", "Banana", "Grapes"}
	// fmt.Printf("What type is this %T\n ", fruits)
	// fmt.Println(fruits)
	// fmt.Println("Fruits are: ", len(fruits))

	// Example 2
	fruits = append(fruits, "Papaya", "Pineapple")
	fmt.Println(fruits)
	// fmt.Println("Fruits are: ", len(fruits))

	// Example 3
	//fruits = append(fruits[1:])  // ////	Fruits ignore 0 Start 1 to end
	//fruits = append(fruits[1:3]) // //// Fruits ignore 0 Start 1 to 3 but not include 3
	fruits = fruits[:3] // //// Fruits ignore 3 Start 0 to 3 but not include 3
	fmt.Println(fruits)

	// Example 4
	highScores := make([]int, 4) // make is used to create a slice with a specific length and capacity
	highScores[0] = 500
	highScores[1] = 800
	highScores[2] = 400
	highScores[3] = 900
	// highScores[4] = 200

	highScores = append(highScores, 555, 666, 777)

	fmt.Println(highScores)

	sort.Ints(highScores) // sort is used to sort the slice in ascending order
	fmt.Println(highScores)
	fmt.Println(sort.IntsAreSorted(highScores)) // sort.IntsAreSorted is used to check if the slice is sorted or not

	// How to remove a value from slice based on index
	var courses = []string{"ReactJS", "NodeJS", "Angular", "VueJS", "Django", "Flask", "SpringBoot"}
	fmt.Println(courses)
	var index int = 2
	// //Checking
	//courses = append(courses[:index]) // Remove "Angular" from the slice
	//fmt.Println(courses)	// [ReactJS NodeJS]
	courses = append(courses[:index], courses[index+1:]...) // Remove "Angular" from the slice and keep the rest of the elements
	fmt.Println(courses)

}
