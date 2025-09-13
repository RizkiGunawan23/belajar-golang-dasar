package main

import "fmt"

type Customer struct {
	Name, Address string
	Age           int
}

func (customer Customer) sayHello(name string) {
	fmt.Println("Hello", name, "My name is", customer.Name)
}

func main() {
	var customer1 Customer
	customer1.Name = "Rizki"
	customer1.Address = "Bandung"
	customer1.Age = 21
	fmt.Println(customer1)
	fmt.Println(customer1.Name)
	fmt.Println(customer1.Address)
	fmt.Println(customer1.Age)
	customer1.sayHello("Joko")

	customer2 := Customer{
		Name:    "Joko",
		Address: "Jakarta",
		Age:     25,
	}
	fmt.Println(customer2)
	fmt.Println(customer2.Name)
	fmt.Println(customer2.Address)
	fmt.Println(customer2.Age)
	customer2.sayHello("Budi")

	customer3 := Customer{"Budi", "Bali", 30}
	fmt.Println(customer3)
	fmt.Println(customer3.Name)
	fmt.Println(customer3.Address)
	fmt.Println(customer3.Age)
	customer3.sayHello("Rizki")
}
