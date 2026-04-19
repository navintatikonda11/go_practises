package main

import (
	"fmt"
	"time"
)

func main() {
	println("Welcome to Time in Go")

	// presentTime := time.Now()
	// fmt.Println("Current Time in String:- ", presentTime.Format("01-02-2006 Monday 15:04:05"))
	// fmt.Println("Current Time:- ", presentTime)

	// // createdDate := time.Date(2020, time.April, 5, 23, 0, 0, 0, time.UTC)
	// // fmt.Println("Created Date:- ", createdDate)

	// // // // //

	// location, location_err := time.LoadLocation("Asia/Kolkata")
	// location, location_err := time.LoadLocation("America/Chicago")

	// if location_err != nil {
	// 	fmt.Println("Location Error :- ", location_err)
	// 	return
	// }

	// +++++++++++ EXAMPLE 22222 +++++++++++ //
	// timeInIST := time.Now().In(location)
	// fmt.Println("IST Time:- ", timeInIST)

	// now := time.Now()

	// india, _ := time.LoadLocation("Asia/Kolkata")
	// usa, _ := time.LoadLocation("America/New_York")

	// fmt.Println("Local:", now)
	// fmt.Println("India:", now.In(india))
	// fmt.Println("USA:", now.In(usa))

	// // ++++++++ My Personal Examples ++++++++ // //

	// // Example 1

	currTime := time.Now().Format("2006-01-02 15:04:05 Monday PM") // 24 hour format 15:
	// currTime := time.Now().Format("2006-01-02 03:04:05 PM")	// 12 hour format 03:
	fmt.Println("Current Time :- ", currTime)

	loc, err := time.LoadLocation("Asia/Dubai")
	// loc, err := time.LoadLocation("Asia/Seoul")
	if err != nil {
		fmt.Println("Error:- ", err)
	}

	timeUAE := time.Now().In(loc)
	// timeUAE, _ := time.ParseInLocation("2006, 01, 02 03, 04, 05 PM", "2024, 01, 15 02, 30, 45 PM", location)
	timeFormat := timeUAE.Format("2006-01-02 03:04:05 PM")
	fmt.Println("UAE time :- ", timeFormat)

}
