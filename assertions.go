package main

import "fmt"

func Random() any {
	return "Junior"
}

func main() {
	resault := Random()
	switch value := resault.(type) {
	case string:
		fmt.Println("String :", value)
	case int:
		fmt.Println("Int :", value)
	default:
		fmt.Println("Unknown", value)
	}

	// Dibawah adalah cara manual
	/***
	data := Random()
	conversiString := data.(string)
	fmt.Println(conversiString)
	*/
}

// 45 Pointer
