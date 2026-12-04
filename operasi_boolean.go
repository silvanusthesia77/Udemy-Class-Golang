package main

import "fmt"

func main() {
	var nilaiAkhir = 70
	var absensi = 80
	var lulusNilaiAkhir = nilaiAkhir > 75
	var lulusAbsen = absensi > 65

	var lulus = lulusNilaiAkhir && lulusAbsen
	fmt.Println(lulus)

}
