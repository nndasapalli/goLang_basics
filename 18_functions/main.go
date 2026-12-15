package main

import "fmt"

// add returns the sum of two integers.
func add(x, y int) int {
	return x + y
}

// sumAndProduct returns the sum and product of two integers.
func sumAndProduct(x, y int) (int, int) {
	return x + y, x * y
}

// main calls functions and demonstrates receiving or ignoring return values.
func main() {
	a := 42
	b := 13

	fmt.Println("Sum:", add(a, b))

	sum, product := sumAndProduct(a, b)
	fmt.Println("Sum and Product:", sum, product)

	onlySum, _ := sumAndProduct(a, b)
	fmt.Println("Only Sum:", onlySum)
}
