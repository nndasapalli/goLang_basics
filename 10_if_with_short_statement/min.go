package main

import "fmt"

// main declares a temporary total in an if statement's initialization clause.
func main() {
	items := 3
	pricePerItem := 20.0

	// total is scoped to this if/else statement.
	if total := float64(items) * pricePerItem; total > 50 {
		fmt.Println("Total cost is greater than $50. Total:", total)
	} else {
		fmt.Println("Total cost is less than or equal to $50. Total:", total)
	}
}
