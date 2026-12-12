package main

import (
	"fmt"

	"github.com/silvanusthesia77/Udemy-Class-Golang/database"
	_ "github.com/silvanusthesia77/Udemy-Class-Golang/internal"
)

func main() {
	fmt.Println(database.GetDataBase())
}
