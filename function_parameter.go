package main

import "fmt"

func SaidHi(firstName string, lastName string) {
	fmt.Println("Hi, ", firstName, lastName)
}
func main() {
	SaidHi("thoby ", "Junior")
	SaidHi("Luiz ", "Arthur")
}
