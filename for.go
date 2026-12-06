package main

import (
	"fmt"
)

func main() {

	// counter := 1
	// for counter <= 5 {
	// 	fmt.Println("Hasil =", counter)
	// 	counter++
	// }
	// fmt.Println("\n=======Selesai=========\n")

	for counter := 0; counter < 5; counter++ {
		fmt.Println("Nlai =", counter)
	}

	names := []string{"Eko", "Kurniawan", "Khannady"}
	for i := 0; i < len(names); i++ {
		fmt.Println(names[i]) // Cara Yang Manual
	}

	for index, value := range names {
		fmt.Println("Index", index, "=", value) // Cara yang tidak manual
	}
}
