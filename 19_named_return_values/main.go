package main

import "fmt"

// divide uses named results so it can assign each result before a bare return.
// The caller must pass a nonzero divisor.
func divide(a, b int) (quotient int, remainder int) {
	quotient = a / b
	remainder = a % b
	return
}

// main prints both values returned by divide.
func main() {
	a := 42
	b := 13

	quotient, remainder := divide(a, b)
	fmt.Println("Quotient:", quotient, "Remainder:", remainder)
}
