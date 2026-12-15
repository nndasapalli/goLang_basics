package main

import "fmt"

// main demonstrates declaring variables with explicit types and assigning values.
func main() {
	// A variable declared without an initial value starts with its type's zero value.
	var name string
	name = "John Doe"

	// These declarations specify both the type and initial value.
	var age int = 25
	var height float64 = 5.9

	// The zero value for bool is false; this assignment changes it to true.
	var isStudent bool
	isStudent = true

	fmt.Println("Name:", name)
	fmt.Println("Age:", age)
	fmt.Println("Height:", height)
	fmt.Println("Is Student:", isStudent)
}
