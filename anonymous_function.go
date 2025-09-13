package main

import "fmt"

type IsBlacklisted func(string) bool

func registerUser(name string, isBlacklisted IsBlacklisted) {
	if isBlacklisted(name) {
		fmt.Println("User is blacklisted:", name)
		return
	}
	fmt.Println("User registered:", name)

}

func main() {
	isBlackListed := func(name string) bool {
		return name == "Anjing"
	}
	registerUser("Rizki", isBlackListed)
	registerUser("Anjing", func(name string) bool {
		return name == "Anjing"
	})
}
