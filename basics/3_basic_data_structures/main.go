package main

import (
	"fmt"
)

func main() {
	// Arrays
	numbers := [5]int{10, 20, 30, 40, 50}
	fmt.Printf("Array: %v of length: %d\n", numbers, len(numbers))

	// numbersAtInit := [...]int{10, 20, 30, 40, 50}

	matrix := [2][3]int{
		{1, 2, 3},
		{4, 5, 6},
	}

	fmt.Printf("Matrix: %v\n", matrix)

	// Slices
	// allNumbers := numbers[:]
	// firstThree := numbers[0:3]

	fruits := []string{"Apple", "Orange", "Pear"}
	fmt.Printf("Fruits: %v\n", fruits)

	fruits = append(fruits, "Kiwi")
	fmt.Printf("Fruits after append: %v\n", fruits)

	moreFruits := []string{"Blueberry", "Banana", "Pineapple"}
	fruits = append(fruits, moreFruits...)
	fmt.Printf("Fruits after append slice: %v\n", fruits)

	// In range for loops
	for index, value := range numbers {
		fmt.Printf("index %d, value %d\n", index, value)
	}

	for _, value := range fruits {
		fmt.Printf("Value [%s]\n", value)
	}

	// Maps
	capitalCities := map[string]string{
		"USA":   "Washignton, D.C.",
		"India": "New Delhi",
		"UK":    "London",
	}

	capital, exists := capitalCities["Germany"]
	if exists {
		fmt.Println("This is the capital", capital)
	} else {
		fmt.Println("Does not exist")
	}

	delete(capitalCities, "India")
	fmt.Printf("New Map: %v\n", capitalCities)
}
