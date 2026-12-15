package main

import (
	"fmt"
	"strings"
)

// main demonstrates joining strings and using a function from strings.
func main() {
	firstName := "John"
	lastName := "Doe"
	fullName := firstName + " " + lastName

	fmt.Println("Full Name:", fullName)
	// ToUpper returns a new uppercase string; it does not change firstName.
	fmt.Println(strings.ToUpper(firstName))
}
