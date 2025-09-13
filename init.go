package main

import (
	"belajar-golang-dasar/database"
	// _ artinya akan tetap import package walaupun tidak digunakan
	// ini berguna ketika kita hanya ingin menjalankan init() di package tersebut
	// jika tidak menggunakan _ maka akan error karena package tidak digunakan
	_ "belajar-golang-dasar/internal"
	"fmt"
)

func main() {
	fmt.Println(database.GetDatabase())
}
