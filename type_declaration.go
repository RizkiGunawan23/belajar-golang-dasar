package main

import "fmt"

func main() {
	type NoKTP string

	var ktpEki NoKTP = "11111111111"
	var contoh string = "22222222222"
	var contohKTP NoKTP = NoKTP(contoh)

	fmt.Println(ktpEki)
	fmt.Println(contohKTP)
}
