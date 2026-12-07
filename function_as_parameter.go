package main

import (
	"fmt"
	"strings"
)

// type Filter func(string)string
// diatas adalah cara singatnya

func GetFlter(name string, filter func(string) string) {
	filterName := filter(name)
	fmt.Println("Hi, ", filterName)
}
func FilterWords(name string) string {
	if name == "Biba" {
		return "Done"
	} else {
		return name
	}
}
func Validasi(name string) string {
	if name == "Jihan" {
		return "I Love You"
	} else {
		return name
	}
}
func main() {
	GetFlter("Biba", FilterWords)
	resault := FilterWords
	GetFlter("Luiz", resault)

	fmt.Println("\n", strings.Repeat("#", 45), "\n")

	GetFlter("Jihan", Validasi)
}

// 34 Anonimus Function
