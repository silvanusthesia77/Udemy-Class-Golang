package main

import "fmt"

type Man struct {
	Name string
}

func (man *Man) Married() {
	man.Name = "Mr. " + man.Name
}
func main() {
	junior := Man{"Junior"}
	junior.Married()
	fmt.Println(junior)
}

// 50 Package dan Import
