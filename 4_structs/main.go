package main

import (
	"fmt"
)

type Person struct {
	Name string
	Age  int
}

func main() {
	person := Person{Name: "John", Age: 25}
	fmt.Printf("Person: %+v\n", person)

	employee := struct {
		name string
		id   int
	}{
		name: "Alice",
		id:   123,
	}
	fmt.Printf("Employee: %+v\n", employee)

	type Address struct {
		Street string
		City   string
	}

	type Contact struct {
		Name    string
		Address Address
		Phone   string
	}

	contact := Contact{
		Name: "Mark",
		Address: Address{
			Street: "123 Main Street",
			City:   "Anytown",
		},
	}

	fmt.Printf("Contact: %+v\n", contact)

	// Pass by value
	fmt.Println("Name before", person.Name)
	modifyPersonName(person, "Batman")
	fmt.Println("Name after pass by value", person.Name)

	// Pass by reference
	modifyPersonNamePointer(&person, "Wick")
	fmt.Printf("Passed by reference %+v\n", person)

	person.structMethodModifyPersonName("Winston")
	fmt.Printf("Passed by reference in a struct method %+v\n", person)

	x := 20
	ptr := &x
	fmt.Printf("value of x: %d, and address of x: %p\n", x, ptr)
	*ptr = 30
	fmt.Printf("value of x after reassignment of pointer: %d, and address of x: %p\n", x, ptr)
}

func modifyPersonName(p Person, name string) {
	p.Name = name
	fmt.Println("modifyPersonName Function scope: new name", p.Name)
}

func modifyPersonNamePointer(p *Person, name string) {
	p.Name = name
}

func (p *Person) structMethodModifyPersonName(name string) {
	p.Name = name
}
