package main

import "fmt"

func GetFunc(name string) string {
	return "Hi, " + name
}
func main() {
	resault := GetFunc
	fmt.Println(resault("Thoby"))
}
