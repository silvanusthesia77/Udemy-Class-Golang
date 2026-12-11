package main

import "fmt"

type Address struct {
	City, Province, Country string
}

func main() {
	/*
		adress1 := Address{"Subang", "Jawa Barat", "Indonesia"}
		adress2 := adress1
		adress2.City = "Bandung"

		fmt.Println(adress1) // tidak berubah
		fmt.Println(adress2) // berubah menjadi bandung
	*/

	adress1 := Address{"Subang", "Jawa Barat", "Indonesia"}
	var adress2 *Address = &adress1 // kalau kita mau buat jadi pointer cukup tambah (&)
	adress2.City = "Bandung"

	fmt.Println(adress1) // Ikut Berubah
	fmt.Println(adress2) // berubah menjadi bandung
}
