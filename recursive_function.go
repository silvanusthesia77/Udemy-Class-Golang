package main

import "fmt"

func factorialRecrusiv(value int) int {
	resault := 1
	for i := value; i > 0; i-- {
		resault *= i
	}
	return resault
}
func main() {
	fmt.Println(factorialRecrusiv(5))
	fmt.Println(recrusive(5))
}
func recrusive(value int) int {
	if value == 1 {
		return 1
	} else {
		return value * factorialRecrusiv(value-1)
	}
}
