package main

import "fmt"

type Biodata struct {
	City, Province, Country string
}

func ChangeCountryToIndonesia(biodata *Biodata) {
	biodata.Country = "Indonesia"
	biodata.City = "Sorong"
	biodata.Province = "Papua Barat Daya"
}
func main() {
	biodata := Biodata{}
	ChangeCountryToIndonesia(&biodata)
	fmt.Println(biodata)
}
