package main

import "fmt"

func endApp() {
	fmt.Println("Selesai")
}
func runApp(error bool) {
	defer endApp()
	if error {
		panic("Upzz Erorr")
	}
}

func main() {
	runApp(false)
}
