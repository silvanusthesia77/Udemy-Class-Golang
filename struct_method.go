package main

import "fmt"

type Player struct {
	Name     string
	Age      int
	Position string
}

func (p Player) sayHello(name string) {
	fmt.Println("Hi, ", name, "My Name Is ", p.Name)
}
func main() {
	junior := Player{Name: "Junior Thb"}
	Luiz := Player{Name: "Junior Thb"}
	junior.sayHello("Biba")
	Luiz.sayHello("Arthur")
}
