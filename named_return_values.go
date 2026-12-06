package main

import "fmt"

func GetReturnValues() (firstName, midleName, lastName string) {
	firstName = "Luiz"
	midleName = "Arthur"
	lastName = "Kandmy"
	return firstName, midleName, lastName
}
func main() {
	firstName, midleName, lastName := GetReturnValues()
	fmt.Println(firstName, midleName, lastName)
}
