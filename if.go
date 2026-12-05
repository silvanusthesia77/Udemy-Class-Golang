package main

import "fmt"

func main() {
	name := "Biba"

	if name == "eko" {
		fmt.Println("Hi,  Eko")
	} else if name == "Luiz" {
		fmt.Println("Hi, Luiz")
	} else if name == "Junior" {
		fmt.Println("Hi, Junior")
	} else {
		fmt.Println("Hi, Boleh Kenalan ?")
	}

	if length := len(name); length > 5 {
		fmt.Println("Nama Telalu Panjang")
	} else {
		fmt.Println("Nama Sudah Benar")
	}
}

// Switch Expression
