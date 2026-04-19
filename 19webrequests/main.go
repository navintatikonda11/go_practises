package main

import (
	"fmt"
	"io"
	"net/http"
)

const url = "http://www.google.com/robots.txt"

func main() {
	fmt.Println("Welcome to Web Requests in Golang")

	resURL, err := http.Get(url)
	checkNilErr(err)

	fmt.Printf("Response type is: %T\n", resURL)

	// //ioutil.ReadAll() // This is Deprecated us ( io.ReadAll )
	databytes, err := io.ReadAll(resURL.Body)
	defer resURL.Body.Close()

	checkNilErr(err)

	content := string(databytes)

	fmt.Println("Content is:\n\n", content)
	// fmt.Printf("Conetent is \n ", content)

}

func checkNilErr(err error) {
	if err != nil {
		panic(err)
	}
}
