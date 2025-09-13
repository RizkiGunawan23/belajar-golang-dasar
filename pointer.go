package main

import "fmt"

type Address struct {
	City, Province, Country string
}

func main() {
	address1 := Address{"Bandung", "Jawa Barat", "Indonesia"}
	// pass by value, artinya copy value dari address1 ke address2
	// sehingga address1 dan address2 memiliki alamat memori yang berbeda
	address2 := address1

	address2.City = "Jakarta"
	fmt.Println(address1)
	fmt.Println(address2)

	// pass by reference, artinya address2Pointer menyimpan alamat memori dari address1
	// sehingga address1 dan address2Pointer memiliki alamat memori yang sama
	// jika kita mengubah value dari address2Pointer, maka value dari address1 juga akan berubah
	address2Pointer := &address1
	address2Pointer.City = "Surabaya"
	fmt.Println(address1)
	fmt.Println(*address2Pointer)

}
