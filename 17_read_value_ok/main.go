package main

import "fmt"

// main demonstrates comma-ok map lookups and iterating over map entries.
func main() {
	ages := map[string]int{
		"Alice":   30,
		"Bob":     25,
		"Charlie": 35,
	}

	// The second lookup result reports whether the key exists.
	age, ok := ages["Alice"]
	if ok {
		fmt.Println("Alice's age:", age)
	}

	// A missing key returns the value type's zero value and sets ok to false.
	missingAge, ok := ages["David"]
	if ok {
		fmt.Println("David's age:", missingAge)
	} else {
		fmt.Println("David was not found")
	}

	prices := map[string]float64{
		"apple":  1.50,
		"banana": 0.75,
		"orange": 1.25,
	}

	total := 0.0
	// Maps can be ranged over as key-value pairs; their order is unspecified.
	for fruit, price := range prices {
		fmt.Println(fruit, ":", price)
		total += price
	}
	fmt.Println("Total:", total)

	// Omitting the value iterates over keys only.
	for fruit := range prices {
		fmt.Println(fruit)
	}
	// The blank identifier ignores the key when only values are needed.
	for _, price := range prices {
		fmt.Println(price)
	}
}
