package main

import (
	"fmt"
	"strings"
)

func main() {
	Names := map[int]string{
		1: "John",
		2: "Mikel",
		3: "Junior",
	}
	fmt.Println(Names)

	biodata := map[string]int{
		"Hasil":  100,
		"Jumlah": 120,
	}
	fmt.Println(biodata["Hasil"])
	fmt.Println(len(biodata))
	Names[1] = "Luiz Arthur"
	fmt.Println(Names)

	fmt.Println("\n", strings.Repeat("#", 40), "\n")

	sekolah := make(map[string]string)
	sekolah["Sekolah Dasar"] = "SD Negeri 15 Wermith"
	sekolah["Menegah"] = "SMP Negeri 2 Teminabuan"
	sekolah["Menegah Atas"] = "SMA"

	delete(sekolah, "Menegah Atas") // cara hapus
	fmt.Println(sekolah)

}
