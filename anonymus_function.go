package main

import "fmt"

type Block func(string) bool

func registerUsers(name string, block Block) {
	if block(name) {
		fmt.Println("Name Has Blocked => ", name)
	} else {
		fmt.Println("Welcome", name)
	}
}
func main() {
	register := func(name string) bool {
		return name == "Anjing"
	}
	registerUsers("Luiz Arthur", register)

	registerUsers("Anjing", func(name string) bool {
		return name == "Anjing"
	})
}
