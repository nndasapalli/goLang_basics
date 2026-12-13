package main

import "fmt"

func main() {
	const pi = 3.14159
	const appName = "MyApp"
	const maxUsers = 100

	fmt.Println("Value of pi:", pi)
	fmt.Println("Application Name:", appName)
	fmt.Println("Maximum Users:", maxUsers)

	// Constants can also be used in expressions
	const radius = 5.0
	const area = pi * radius * radius
	fmt.Println("Area of Circle with radius", radius, "is:", area)

	// typed constans
	const typedPi float64 = 3.14159
	const typedMaxUsers int = 100
	const typedAppName string = "MyTypedApp"

	fmt.Println("Typed Value of pi:", typedPi)
	fmt.Println("Typed Application Name:", typedAppName)
	fmt.Println("Typed Maximum Users:", typedMaxUsers)
}
