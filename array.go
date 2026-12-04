package main

import "fmt"

func main() {
	var names [3]string
	names[0] = "Eko"
	names[1] = "Kurinawan"
	names[2] = "Khandy"

	fmt.Println(names[0])
	fmt.Println(names[1])
	fmt.Println(names[2])

	var values = [...]int{
		10,
		20,
		30,
		40,
	}
	for _, v := range values {
		fmt.Println(v)
	}
	values[0] = 100
	fmt.Println(values)
	fmt.Println(len(values))

}
