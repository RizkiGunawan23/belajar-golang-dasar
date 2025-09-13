package main

import "fmt"

func main() {
	var names [3]string

	names[0] = "Rizki"
	names[1] = "Silent"
	names[2] = "Gunawan"

	fmt.Println(names[0])
	fmt.Println(names[1])
	fmt.Println(names[2])

	// names[3] = "Budi" // akan error karena index diluar batas array

	var values = [3]int{
		90, 80, 95,
	}

	fmt.Println(values)

	// array yang panjanganya tidak diketahui, tapi harus diisi langsung di awal deklarasi
	// compiler akan menghitung panjang array nya
	var fruits = [...]string{
		"apple",
		"banana",
	}

	fmt.Println(fruits)
	fmt.Println(len(fruits)) // untuk mengetahui panjang array
	// fruits[2] = "grape"
}
