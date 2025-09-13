package main

import "fmt"

type Address struct {
	City, Province, Country string
}

func main() {
	address1 := Address{"Bandung", "Jawa Barat", "Indonesia"}
	address1 = Address{"Bandung", "Jawa Barat", "Indonesia Baru"}

	address2Pointer := &address1
	address2Pointer.City = "Surabaya"
	fmt.Println(address1)
	fmt.Println(address2Pointer)

	*address2Pointer = Address{"Jakarta", "DKI Jakarta", "Indonesia"}
	fmt.Println(address1)
	fmt.Println(address2Pointer)
}
