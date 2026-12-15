package main

import "fmt"

// main uses range to visit each slice element and sum its values.
func main() {
	slice := []int{10, 20, 45, 60}

	total := 0
	// range provides each element's index and value on every iteration.
	for index, value := range slice {
		fmt.Println("Index:", index, "Value:", value)
		total += value
	}

	fmt.Println("Total:", total)
}
