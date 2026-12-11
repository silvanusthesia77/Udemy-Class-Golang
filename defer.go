package main

import (
	"fmt"
)

func loggin() {
	fmt.Println("Selesai Memanggil Function")
}
func runApplication() {
	defer loggin()
	fmt.Println("Run Aplication")
}
func main() {
	runApplication()
}
