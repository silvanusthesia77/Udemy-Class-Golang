package main

import "fmt"

func saidHelloTo(name string) string {
	hello := "Hi, " + name
	return hello
}
func main() {
	resault := saidHelloTo("Biba")
	fmt.Println(resault)

	fmt.Println(saidHelloTo("Junior"))
}
