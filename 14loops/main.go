package main

import "fmt"

func main() {
	fmt.Println("Welcome to Loops in Golang")

	// ( []string or []int etc.. ) this we call Slice in Golang
	days := []string{"Sunday", "Tuesday", "Wednesday", "Friday", "Saturday"}
	fmt.Println(days)

	rougueValue := 1

	// for rougueValue < 10 {
	// 	if rougueValue == 5 {
	// 		break
	// 	}
	// 	fmt.Println("Value is: ", rougueValue)
	// 	rougueValue++
	// }

	for rougueValue < 10 {

		if rougueValue == 2 {
			goto navin
		}

		if rougueValue == 5 {
			rougueValue++
			continue
		}
		fmt.Println("Value is: ", rougueValue)
		rougueValue++
	}

navin:
	fmt.Println("This is Navin")
	// rougueValue++

	// Example 2 ============+++++++++++++++============

	// //// Method 1
	//#Comment This method is not used in Golang and it is not efficient because we are using the index to access the value of the slice
	// for i := range days {
	// 	fmt.Println(days[i])
	// 	// fmt.Printf("The value of index %v is %v\n", i, days[i])
	// 	// fmt.Printf("The value of days is %v and the index is %v\n", days[i], i)
	// }

	// //// Method 2 (Most important is this method)
	//#Comment This method is more used in Golang and it is more efficient than the above method
	// for _, day := range days {
	// for index, day := range days {
	// 	// fmt.Println(day)
	// 	fmt.Printf("Index is %v and Day is %v\n", index, day)
	// }

	// Example 1 ============+++++++++++++++============
	// count := len(days)
	// // //// Method 1
	// //#Comment This method is not used in Golang and it is not efficient because we are using the index to access the value of the slice
	// for i := 0; i < len(days); i++ {
	// 	fmt.Println(days[i])
	// }

	// /// Method 2
	// for i := 0; i < count; i++ {
	// 	fmt.Println(days[i])
	// }

	// //// Method 3
	//#Comment This method is more used in Golang and it is more efficient than the above method because we are using the range keyword to access the value of the slice and we are not using the index to access the value of the slice
	// for i := 0; i < count; i++ {
	// 	fmt.Printf("The value of index %v is %v\n", i, days[i])
	// 	// fmt.Printf("The value of days is %v and the index is %v\n", days[i], i)
	// }

}
