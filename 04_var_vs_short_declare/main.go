package main

import "fmt"

// main compares explicit declarations, type inference, and short declarations.
func main() {
	var city string
	city = "Bengaluru"

	// The compiler infers state to be a string from its initial value.
	var state = "Karnataka"

	// Short declarations infer the type and are available inside functions.
	country := "India"
	pincode := 560105

	// Multiple variables can be declared and initialized in one statement.
	address, phone := "123, MG Road", 9876543210

	fmt.Println("Address:", address)
	fmt.Println("Phone:", phone)
	fmt.Println("City:", city)
	fmt.Println("State:", state)
	fmt.Println("Country:", country)
	fmt.Println("Pincode:", pincode)
}
