package main

import "fmt"

func main() {
	// var person = map[string]string{
	// "name": ""
	// }
	// person["name"] = "Rizki"
	// person["address"] = "Bandung"
	person := map[string]string{
		"name":    "Rizki",
		"address": "Bandung",
	}
	fmt.Println(person)
	fmt.Println(person["name"])
	fmt.Println(person["address"])
	fmt.Println(person["salah"])

	book := make(map[string]string)
	book["title"] = "Belajar GoLang"
	book["author"] = "Rizki"
	book["wrong"] = "Salah"
	fmt.Println(book)
	delete(book, "wrong")
	fmt.Println(book)
}
