package main

import "fmt"

func GetValue() (string, string) {
	return "Biba ", "Junior"
}
func main() {
	// firstName, LastName := GetValue()
	// fmt.Println(firstName, LastName)
	_, LastName := GetValue()
	fmt.Println(LastName)
}
