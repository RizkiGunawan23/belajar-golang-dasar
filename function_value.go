package main

import "fmt"

func getGoodBye(name string) string {
	return "Good Bye " + name
}

func main() {
	goodBye1 := getGoodBye
	fmt.Println(goodBye1("Rizki"))
	goodBye2 := getGoodBye
	fmt.Println(goodBye2("Gunawan"))
}
