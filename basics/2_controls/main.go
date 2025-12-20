package main

import (
	"fmt"
)

func main() {
	age := 30
	if age >= 18 {
		fmt.Println("You can buy Alcohol")
	} else {
		fmt.Println("No Alcohol for you")
	}

	day := "Tuesday"

	switch day {
	case "Monday":
		fmt.Println("Start of the week")
	case "Tuesday", "Wednesday", "Thursday":
		fmt.Println("Midweek")
	default:
		fmt.Println("Weekend!")
	}

	for i := 0; i < 5; i++ {
		fmt.Printf("This is i: %d\n", i)
	}

	// While Loop Equivalent
	counter := 0
	for counter < 3 {
		fmt.Println("This is counter:", counter)
		counter++
	}

	// Infinite Loops
	iterations := 0
	for {
		if iterations > 3 {
			break
		}
		iterations++
	}

}
