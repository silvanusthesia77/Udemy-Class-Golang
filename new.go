package main

import "fmt"

type Alamat struct {
	City, Province, Country string
}

func main() {
	var adress1 *Alamat = new(Alamat)
	adress2 := adress1
	adress2.Country = "Spain"

	fmt.Println(adress1)
	fmt.Println(adress2)
}
