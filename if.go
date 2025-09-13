package main

import "fmt"

func main() {
	name := "Rizki"

	if length := len(name); length < 3 {
		fmt.Println("Name is too short")
	} else {
		fmt.Println("Name is valid")
	}
}
