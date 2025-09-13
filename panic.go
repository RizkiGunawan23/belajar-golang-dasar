package main

import "fmt"

func endApp() {
	fmt.Println("Application is stopped")
	// Cara benar dalam penggunaan recover
	// Cara ini benar karena recover dipanggil di dalam function yang di-defer
	message := recover()
	fmt.Println("Panic message:", message)
}

func runApp(error bool) {
	defer endApp()
	if error {
		panic("Application is error")
	}
	fmt.Println("Application is running")

	// Cara salah dalam penggunaan recover
	// Cara ini salah karena recover tidak pernah terpanggil
	// message := recover()
	// fmt.Println("Panic message:", message)
}

func main() {
	runApp(true)
	fmt.Println("After runApp")
}
