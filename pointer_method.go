package main

import "fmt"

type Man struct {
	Name string
}

// Harus memakai pointer receiver agar perubahan pada struct dapat terjadi
// Jika memakai value receiver, perubahan pada struct tidak akan terjadi
// Karena yang diubah adalah salinan dari struct tersebut
// Jadi, jika ingin mengubah nilai pada struct, harus memakai pointer receiver
// func (man Man) Married() {
func (man *Man) Married() {
	man.Name = "Mr. " + man.Name
}

func main() {
	man1 := Man{
		Name: "Rizki",
	}
	man1.Married()
	fmt.Println(man1)
}
