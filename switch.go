package main

import "fmt"

func main() {
	name := "Rizki"

	// switch case di GoLang tidak perlu break
	// otomatis break ketika sudah menemukan case yang sesuai
	// jika tidak ada case yang sesuai, maka akan menjalankan default
	switch name {
	case "Rizki":
		fmt.Println("Hello Rizki")
	case "Budi":
		fmt.Println("Hello Budi")
	default:
		fmt.Println("Hello Guest")
	}

	switch length := len(name); length > 5 {
	case true:
		fmt.Println("Nama terlalu panjang")
	case false:
		fmt.Println("Nama sudah benar")
	}

	// disarankan menggunakan if saja untuk kondisi seperti di bawah ini
	length := len(name)
	switch {
	case length > 10:
		fmt.Println("Nama terlalu panjang")
	case length > 5:
		fmt.Println("Nama sudah benar")
	default:
		fmt.Println("Nama terlalu pendek")
	}
}
