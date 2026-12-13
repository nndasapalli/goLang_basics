package main

import "fmt"

func main() {
	items := 3
	pricePerItem := 20.0

	if total := float64(items) * pricePerItem; total > 50 {
		fmt.Println("Total cost is greater than $50. Total:", total)
	} else {
		fmt.Println("Total cost is less than or equal to $50. Total:", total)
	}
}
