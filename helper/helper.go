package helper

import "fmt"

// error karena harus ada kata kunci var
// hal ini karena variabel di luar function, maka harus ada kata kunci var
// version := "1.0.0"
// Application := "Golang"
var version = "1.0.0"
var Application = "Golang"

func sayGoodBye(name string) string {
	return "Good Bye " + name
}

func SayHello(name string) string {
	return "Hello " + name
}

func Contoh() {
	fmt.Println(version)
	fmt.Println(sayGoodBye("Rizki"))
}
