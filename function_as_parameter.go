package main

import "fmt"

type Filter func(string) string

func sayHelloWithFilter(name string, filter Filter) {
	fmt.Println("Hello", filter(name))
}

func spamFilter(name string) string {
	if name == "anjing" {
		return "..."
	}
	return name
}

func main() {
	sayHelloWithFilter("Rizki", spamFilter)
	sayHelloWithFilter("anjing", spamFilter)
	filter := spamFilter
	sayHelloWithFilter("Budi", filter)
}
