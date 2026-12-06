package main

import "fmt"

func sayHello(firstName string, lastName string) string {
	return "Hi, " + firstName + lastName
}

func main() {
	var biodata = sayHello("Wanus ", "Thesia")
	fmt.Println(biodata)
}

// Function Parameter 27
