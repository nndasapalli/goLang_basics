package main

import "fmt"

// main demonstrates the three-clause for loop and a running sum.
func main() {
	// The loop's initialization, condition, and post statement control iteration.
	for i := 0; i < 5; i++ {
		fmt.Println(i)
	}

	number := 10
	sum := 0
	// Add each integer from 1 through number to the running total.
	for i := 1; i <= number; i++ {
		sum += i
	}
	fmt.Println("Sum of first", number, "numbers is:", sum)

}
