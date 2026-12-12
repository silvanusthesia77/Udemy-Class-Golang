package main

import (
	"errors"
	"fmt"
)

func Pembagian(nilai int, pembagian int) (int, error) {
	if pembagian == 0 {
		return 0, errors.New("Pembagian Dengan Nol !!")
	} else {
		return nilai / pembagian, nil
	}
}

func main() {
	resault, err := Pembagian(100, 10)
	if err == nil {
		fmt.Println("Hasil =", resault)
	} else {
		fmt.Println("Error =", err.Error())
	}
}

// 54 Membuat Custome error
