package main

import "fmt"

func EndApp() {
	fmt.Println("End App")
	message := recover()
	fmt.Println("Tejadi Panic", message)
}
func RunApp(error bool) {
	defer EndApp()
	if error {
		panic("Uppzzz")
	}
}
func main() {
	RunApp(true)
	fmt.Println("Welcome Junior")
}
