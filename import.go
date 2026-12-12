package main

import (
	"fmt"

	"github.com/silvanusthesia77/Udemy-Class-Golang/helper"
)

func main() {
	resault := helper.SayHello("Junior")
	fmt.Println(resault)
	fmt.Println(helper.Application)

	helper.GetAplication()

	hasil := helper.Player{Name: "Biba", Alamat: "Pelangi", Position: "Right Wings"}
	fmt.Println(hasil)

}

// 52 Package initialization
