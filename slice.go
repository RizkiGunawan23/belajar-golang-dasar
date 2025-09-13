package main

import "fmt"

func main() {
	names := [...]string{
		"Rizki",
		"Silent",
		"Gunawan",
		"Joko",
		"Budi",
		"Nugraha",
	}

	slice1 := names[1:4]
	fmt.Println(slice1)
	fmt.Println(len(slice1))
	fmt.Println(cap(slice1))

	slice2 := names[2:]
	fmt.Println(slice2)
	fmt.Println(len(slice2))
	fmt.Println(cap(slice2))

	slice3 := names[:3]
	fmt.Println(slice3)
	fmt.Println(len(slice3))
	fmt.Println(cap(slice3))

	slice4 := names[:]
	fmt.Println(slice4)
	fmt.Println(len(slice4))
	fmt.Println(cap(slice4))

	days := [...]string{
		"Senin",
		"Selasa",
		"Rabu",
		"Kamis",
		"Jumat",
		"Sabtu",
		"Minggu",
	}
	daySlice1 := days[5:]
	daySlice1[0] = "Sabtu Baru"
	daySlice1[1] = "Minggu Baru"
	fmt.Println(days) // perubahan pada slice akan berpengaruh pada array awal

	daySlice2 := append(daySlice1, "Libur Baru")
	daySlice2[0] = "Ups"
	fmt.Println(daySlice2)
	fmt.Println(days)

	// make(type, length, capacity)
	// length = jumlah data yang bisa ditampung oleh slice
	// capacity = kapasitas maksimal dari slice (default capacity = length)
	// jika kapasitas slice terlampaui, maka otomatis akan dibuatkan array baru
	// oleh karena itu, usahakan kapasitas slice lebih besar dari length
	// agar tidak terjadi alokasi array baru yang berdampak pada performa
	newSlice := make([]string, 2, 5)
	newSlice[0] = "Rizki"
	newSlice[1] = "Gunawan"
	// newSlice[2] = "Silent" // akan error karena index diluar length

	fmt.Println(newSlice)
	fmt.Println(len(newSlice))
	fmt.Println(cap(newSlice))

	newSlice2 := append(newSlice, "Silent")
	fmt.Println(newSlice2)
	fmt.Println(len(newSlice2))
	fmt.Println(cap(newSlice2))

	// jika kapasitas slice belum terlampaui, maka array lama yang digunakan
	// jika mengubah data pada slice tersebut, maka akan berpengaruh pada array lama
	newSlice2[0] = "Budi"
	fmt.Println(newSlice2)
	fmt.Println(newSlice)
	// jika kapasitas slice terlampaui, maka akan dibuatkan array baru
	// jika mengubah data pada slice tersebut, maka tidak berpengaruh pada array lama
	// hal ini karena slice baru tersebut sudah menggunakan array baru
	// dan juga sudah terputus hubungan dengan array lama

	fromSlice := days[:]
	toSlice := make([]string, len(fromSlice), cap(fromSlice))
	// copy data dari fromSlice ke toSlice
	copy(toSlice, fromSlice)
	fmt.Println(fromSlice)
	fmt.Println(toSlice)

	iniArray := [...]int{1, 2, 3, 4, 5}
	iniSlice := []int{1, 2, 3, 4, 5}
	fmt.Println(iniArray)
	fmt.Println(iniSlice)
}
