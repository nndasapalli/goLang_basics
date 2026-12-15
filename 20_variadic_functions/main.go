package main

import "fmt"

// sum accepts zero or more integers as a variadic argument.
func sum(numbers ...int) int {
	total := 0
	for _, number := range numbers {
		total += number
	}
	return total
}

// main demonstrates passing individual values and expanding a slice into arguments.
func main() {
	fmt.Println("Sum:", sum(1, 2, 3, 4))

	numbers := []int{10, 20, 30}
	fmt.Println("Sum of slice:", sum(numbers...))
}
