package main

import (
	"fmt"
)

func main() {
	// Variables
	var name string = "Joker"
	fmt.Printf("My name is %s\n", name)

	age := 40 // <-- Type Inference
	fmt.Printf("I am %d years old\n", age)

	var city string
	city = "Gotham City"
	fmt.Printf("I live in %s\n", city)

	var country, continent string = "USA", "North America"
	fmt.Printf("%s, %s\n", country, continent)

	var (
		isEmployed bool   = true
		salary     int    = 50000
		position   string = "Chaos Lord"
	)

	fmt.Printf("Employed? %t with salary %d as a %s\n", isEmployed, salary, position)

	// Zero (Default) Values
	var defaultInt int
	var defaultFloat float64
	var defaultString string
	var defaultBool bool

	fmt.Println("\nDefaults: ")
	fmt.Printf("\t - int: %d\n", defaultInt)
	fmt.Printf("\t - float64: %.2f\n", defaultFloat)
	fmt.Printf("\t - string: %s\n", defaultString)
	fmt.Printf("\t - bool: %t\n", defaultBool)

	const pi = 3.14
	const typedConst int = 66

	// Enums(?)
	const (
		Jan int = iota + 1 // 1
		Feb                // 2
		Mar                // 3
		Apr                // 4
	)

	fmt.Printf("Jan - %d, Apr - %d\n", Jan, Apr)

	fmt.Printf("Addition 2 + 2 = %d\n", add(2, 2))

	sum, product := sumAndProduct(10, 10)
	fmt.Printf("Sum: %d, Product: %d\n", sum, product)
}

func add(a int, b int) int {
	return a + b
}

func sumAndProduct(a, b int) (int, int) {
	return a + b, a * b
}
