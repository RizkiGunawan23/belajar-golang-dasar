package main

import "fmt"

type validationError struct {
	Message string
}

func (v *validationError) Error() string {
	return v.Message
}

type notFoundError struct {
	Message string
}

func (n *notFoundError) Error() string {
	return n.Message
}

func SaveData(id string, data any) error {
	if id == "" {
		return &validationError{Message: "ID tidak boleh kosong"}
	}

	if data == nil {
		return &notFoundError{Message: "Data tidak ditemukan"}
	}

	return nil
}

func main() {
	// err := SaveData("", nil)
	// err := SaveData("1", nil)
	err := SaveData("1", "cihuy")
	if err != nil {
		// terjadi error

		// if validationErr, ok := err.(*validationError); ok {
		// 	fmt.Println(validationErr.Error())
		// } else if notFoundErr, ok := err.(*notFoundError); ok {
		// 	fmt.Println(notFoundErr.Error())
		// } else {
		// 	fmt.Println("Terjadi kesalahan tidak terduga:", err)
		// }

		switch finalErr := err.(type) {
		case *validationError:
			fmt.Println(finalErr.Error())
		case *notFoundError:
			fmt.Println(finalErr.Error())
		default:
			fmt.Println("Terjadi kesalahan tidak terduga:", finalErr.Error())
		}
	} else {
		// sukses
		fmt.Println("Data berhasil disimpan")
	}
}
