package helper

import "fmt"

func SayHello(name string) string {
	return "Hi, " + name
}

var Application = "Biba"
var nilai = 2 // tidak dapat di akses karena diawali dengan huruf kecil

type Biodata struct {
	Name, Adress, Hobby string
}

func GetAplication() {
	resault := Biodata{"Junior", "Pelangi", "FootBall"}
	fmt.Println(resault)
}

type Player struct {
	Name, Alamat, Position string
}
