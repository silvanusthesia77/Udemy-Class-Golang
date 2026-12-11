package main

import (
	"fmt"
	"strings"
)

type Adress struct {
	City, Province, Contry string
}

func main() {
	var address1 = Adress{"Jayapura", "Papua", "Indonesia"}
	var address2 = &address1
	address2.City = "Abepura"
	fmt.Println(address1)
	fmt.Println(address2)

	fmt.Println("\n", strings.Repeat("#", 45), "\n")

	// address2 = &Adress{"Solo", "Jawa Tengah", "Indonesia"} kalau ini berarti membuat baru
	*address2 = Adress{"Solo", "Jawa Tengah", "Indonesia"} //kalau  ini berarti merubah sesuanya
	fmt.Println(address1)
	fmt.Println(address2)
}
