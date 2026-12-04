package main

import (
	"fmt"
	"strings"
)

func main() {
	names := [...]string{"wanus", "Luiz", "arthur", "khandmy", "biba", "thby", "junior", "sls"}
	slice1 := names[2:]
	slice2 := names[:2]
	slice3 := names[:]
	fmt.Println(slice1)
	fmt.Println(slice2)
	fmt.Println(slice3)
	var toko = []string{"wantex", "Dream", "Luiz", "junior"}
	fmt.Println(toko)

	days := [...]string{"Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu", "Minggu"}
	daySlice1 := days[5:]
	daySlice1[0] = "Sabtu Baru"
	daySlice1[1] = "Selasa Gembira"
	fmt.Println(days)
	daySlice2 := append(slice1, "Cuti Bersama")
	daySlice2[0] = "Upzz"
	fmt.Println(daySlice2)

	daySlice3 := append(daySlice2, "Libur Hari Raya Natal")
	fmt.Println(daySlice3)
	fmt.Println("\n", strings.Repeat("=", 45), "\n")

	Players := make([]string, 2, 5)
	Players[0] = "Rzrwr"
	Players[1] = "Junior"
	// Players[2] = "Junior" // error, harusnya menggunakan append
	fmt.Println(Players)
	fmt.Println(len(Players))
	fmt.Println(cap(Players))

	Players1 := append(Players, "thsl") // cara append yang benar
	fmt.Println(Players1)
	fmt.Println(len(Players1))
	fmt.Println(cap(Players1))
	Players1[0] = "Chris Brown"
	fmt.Println(Players1)
	fmt.Println(Players)
	fmt.Println("\n", strings.Repeat("#", 45), "\n")
	fromSlice := Players[:]
	toSlice := make([]string, len(fromSlice), cap(fromSlice))
	copy(toSlice, fromSlice)
	fmt.Println(fromSlice)
	fmt.Println(toSlice)

	iniArray := [...]int{10, 20, 30}
	iniSlice := []int{10, 20, 30}
	fmt.Println(iniArray)
	fmt.Println(iniSlice)

}

// Tipe Data 21
