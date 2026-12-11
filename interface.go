package main

import "fmt"

type HasName interface {
	Getname() string
}

func HasBiodata(H HasName) {
	fmt.Println("Hi, ", H.Getname())
}

type Person struct {
	Name string
}

func (p Person) Getname() string {
	return p.Name
}

type Animal struct {
	Sex string
}

func (A Animal) Getname() string {
	return A.Sex
}
func main() {
	hasil := Person{Name: "Johhnn"}
	HasBiodata(hasil)

	animal := Animal{Sex: "Male"}
	HasBiodata(animal)
}
