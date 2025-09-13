package main

import "fmt"

func Any(inputType string) any {
	switch inputType {
	case "string":
		return "Rizki"
	case "int":
		return 21
	case "bool":
		return true
	default:
		return "Unsupported type"
	}
}

func main() {
	fmt.Println(Any("string"))
	fmt.Println(Any("int"))
	fmt.Println(Any("bool"))
	fmt.Println(Any("float"))
}
