package main

import (
	"fmt"
	"strings"
)

type Customer struct {
	Name, Address string
	Age           int
}

func main() {
	nama := Customer{
		Name:    "wanus",
		Address: "Sorong",
		Age:     22,
	}
	fmt.Println(nama.Name)

	fmt.Println("\n", strings.Repeat("#", 40), "\n")

	var junior Customer
	junior.Name = "Junior"
	junior.Address = "Batu Lompat"
	junior.Age = 12

	fmt.Println(junior.Name)
	fmt.Println(junior.Address)
	fmt.Println(junior.Age)

	biodata := Customer{"Wanus", "Sorong", 27}
	fmt.Println(biodata.Name)
}

// 40 Struct Method
