package main

import "fmt"

func main() {
	for counter := 1; counter <= 10; counter++ {
		fmt.Println("Perulangan ke-", counter)
	}

	names := []string{
		"Rizki",
		"Silent",
		"Gunawan",
	}
	// hasil dari range adalah key dan value
	// jika awalnya berupa array atau slice, maka yang diambil adalah index dan value
	// jika awalnya berupa map, maka yang diambil adalah key dan value
	// jika ingin mengambil salah satu saja, bisa menggunakan _ (underscore)
	// contoh: for _, value := range names {}
	// contoh: for key, _ := range names {}
	for key, value := range names {
		fmt.Println("Key", key, "Value", value)
	}
}
