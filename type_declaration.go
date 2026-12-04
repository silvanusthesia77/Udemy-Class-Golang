package main

import "fmt"

func main() {
	type NoKtp string

	var ktpEko NoKtp = "92040139880"
	var ktpLuiz string = "21009373"
	var hasilKtp NoKtp = NoKtp(ktpLuiz)
	fmt.Println(ktpEko)
	fmt.Println(NoKtp(hasilKtp))

	var j = 1
	j++ // ini sama seprti j + 1
	j++
	j-- // ini sama seprti j - 1
	fmt.Println("Nilai J = ", j)
}
