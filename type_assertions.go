package main

import "fmt"

func random() any {
	// return "OK"
	// return 42
	return true
}

func main() {
	result := random()

	// resultString := result.(string)
	// fmt.Println(resultString)

	// Type assertion yang salah akan menyebabkan panic
	// karena result sebenarnya adalah string, bukan int
	// resultInt := result.(int)
	// fmt.Println(resultInt)

	var convertedValue any
	switch value := result.(type) {
	case string:
		convertedValue = result.(string)
		fmt.Println("Value", value, "is a string", convertedValue)
	case int:
		convertedValue = result.(int)
		fmt.Println("Value", value, "is an integer", convertedValue)
	default:
		fmt.Println("Unknown type")
	}
}
