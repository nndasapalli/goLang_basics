package main

import "fmt"

// main demonstrates untyped and explicitly typed constants.
func main() {
	// Constants are fixed at compile time and cannot be reassigned.
	const pi = 3.14159
	const appName = "MyApp"
	const maxUsers = 100

	fmt.Println("Value of pi:", pi)
	fmt.Println("Application Name:", appName)
	fmt.Println("Maximum Users:", maxUsers)

	// Constants can be combined in constant expressions.
	const radius = 5.0
	const area = pi * radius * radius
	fmt.Println("Area of Circle with radius", radius, "is:", area)

	// Explicit types constrain which values can be assigned to these constants.
	const typedPi float64 = 3.14159
	const typedMaxUsers int = 100
	const typedAppName string = "MyTypedApp"

	fmt.Println("Typed Value of pi:", typedPi)
	fmt.Println("Typed Application Name:", typedAppName)
	fmt.Println("Typed Maximum Users:", typedMaxUsers)
}
