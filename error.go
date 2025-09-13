package main

import (
	"errors"
	"fmt"
)

func Divide(numerator float64, denominator float64) (float64, error) {
	if denominator == 0.0 {
		return 0.0, errors.New("Tidak bisa membagi dengan nol")
	}
	return numerator / denominator, nil
}

func main() {
	result, err := Divide(10, 0)
	if err != nil {
		fmt.Println("Terjadi kesalahan:", err)
	} else {
		fmt.Println("Hasil pembagian", result)
	}
}
