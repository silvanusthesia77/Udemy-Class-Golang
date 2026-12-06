package main

import (
	"fmt"
	"strings"
)

func sumAll(numbers ...int) int {
	total := 0
	for _, number := range numbers {
		total += number

	}
	return total
}

func main() {
	total := sumAll(10, 10, 10, 10, 10, 10)
	fmt.Println(total)

	numbers := []int{10, 10, 10}
	fmt.Println(sumAll(numbers...)) // ini di conversi dari Slice Ke dalam Array

	fmt.Println("\n", strings.Repeat("#", 45), "\n")

	reault := SLice([]int{10, 20, 30, 40})
	fmt.Println(reault)
}

func SLice(number []int) int {
	total := 0
	for _, value := range number {
		total += value
	}
	return total
}

// Function As value 32
