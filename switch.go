package main

import "fmt"

func main() {
	name := "Joko"

	switch name {
	case "Eko":
		fmt.Println("Hi, Eko")
	case "Joko":
		fmt.Println("Hi, Joko")
	default:
		fmt.Println("Hi, Boleh Kenalan")
	}

	switch length := len(name); length > 4 {
	case true:
		fmt.Println("nama Terlalu Panjang")
	case false:
		fmt.Println("nama sesuai")
	}

	name = "Khanaddy"

	lengt := len(name)

	switch {
	case lengt > 10:
		fmt.Println("Nama Terlalu Panjang")
	case lengt > 5:
		fmt.Println("Nama Lumayang Panjang")
	default:
		fmt.Println("Nama Sudah Benar !!")
	}

}
