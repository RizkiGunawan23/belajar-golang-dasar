package main

import "fmt"

func factorialLoop(n int) int {
	result := 1
	for i := n; i > 0; i-- {
		result = result * i
	}
	return result
}

func factorialRecursive(n int) int {
	if n < 1 {
		return 1
	}
	return n * factorialRecursive(n-1)
}

func main() {
	number := 10
	fmt.Println(factorialLoop(number))
	fmt.Println(factorialRecursive(number))
}
