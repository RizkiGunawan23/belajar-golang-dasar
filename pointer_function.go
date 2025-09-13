package main

import "fmt"

type Address struct {
	City, Province, Country string
}

func ChangeAddressToIndonesia(address Address) {
	address.Country = "Indonesia"
}

func ChangeAddressToIndonesiaWithPointer(address *Address) {
	address.Country = "Indonesia"
}

func main() {
	address := Address{
		City:     "Bandung",
		Province: "Jawa Barat",
	}
	ChangeAddressToIndonesia(address)
	fmt.Println(address)

	ChangeAddressToIndonesiaWithPointer(&address)
	fmt.Println(address)
}
