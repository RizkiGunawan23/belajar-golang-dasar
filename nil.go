package main

import "fmt"

func NewMap(name string) map[string]string {
	if name == "" {
		return nil
	}
	return map[string]string{"name": name}
}

func main() {
	data := NewMap("")
	if data == nil {
		fmt.Println("data is nil")
	} else {
		fmt.Println(data)
	}

	data = NewMap("Rizki")
	if data == nil {
		fmt.Println("data is nil")
	} else {
		fmt.Println(data)
	}
}
