package main

import "fmt"

func sayHello(firstName string, lastName string) {
	fmt.Println("Hello", firstName, lastName)
}

func getHello(name string) string {
	return "Hello " + name
}

func getFullNameWithAge() (string, string, uint8) {
	return "Rizki", "Gunawan", 21
}

func getCompleteName() (firstName2, lastName2 string, age2 uint8) {
	firstName2 = "Rizki2"
	lastName2 = "Gunawan2"
	age2 = 22
	return firstName2, lastName2, age2
}

func main() {
	sayHello("Rizki", "Gunawan")
	result := getHello("Rizki")
	fmt.Println(result)
	// _, _, _ := getFullNameWithAge()
	// firstName, _, _ := getFullNameWithAge()
	// _, lastName, _ := getFullNameWithAge()
	// _, _, age := getFullNameWithAge()
	firstName, lastName, age := getFullNameWithAge()
	fmt.Println(firstName)
	fmt.Println(lastName)
	fmt.Println(age)
	firstName2, lastName2, age2 := getCompleteName()
	fmt.Println(firstName2)
	fmt.Println(lastName2)
	fmt.Println(age2)
}
