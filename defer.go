package main

import "fmt"

func logging() {
	fmt.Println("Selesai memanggil function")
}

func runApplication() {
	// defer digunakan untuk menunda sebuah eksekusi sampai function diatasnya selesai dieksekusi
	// biasanya digunakan untuk melakukan pembersihan resource, seperti menutup koneksi database, menutup koneksi file, dan lain-lain
	// defer akan selalu dieksekusi walaupun terjadi error pada function diatasnya
	defer logging()
	fmt.Println("Run Application")
	// jika memakai pemanggilan biasa, maka jika fungsi ini error,
	// maka fungsi logging tidak akan pernah dipanggil
	// oleh karena itu, gunakanlah defer
	// logging()
}

func main() {
	runApplication()
}
