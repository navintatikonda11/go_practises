package main

import "fmt"

func main() {
	fmt.Println("Welcome to Maps in Golang!")

	// Example 1
	// var myMap map[string]string // This will create a nil map, which cannot be used until it is initialized
	// myMap["name"] = "John" // This will cause a runtime panic because we are trying to assign a value to a nil map

	ProgrammingLanguages := make(map[string]string) // This will create an empty map that can be used to store key-value pairs
	ProgrammingLanguages["JS"] = "JavaScript"
	ProgrammingLanguages["PY"] = "Python"
	ProgrammingLanguages["RB"] = "Ruby"
	ProgrammingLanguages["GO"] = "Golang"
	fmt.Println(ProgrammingLanguages)
	fmt.Println(ProgrammingLanguages["JS"]) // This will print the value associated with the key "JS", which is "JavaScript"

	delete(ProgrammingLanguages, "RB")
	fmt.Println("AF DEL: ", ProgrammingLanguages)

	// loops are internally used to iterate over the map and print the key-value pairs
	for _, value := range ProgrammingLanguages {
		// fmt.Printf("For key v, value is %v\n", value) // This will print the value associated with the key "v", which is the value of the current iteration in the loop
		fmt.Printf("value is %s\n", value)

	}

}
