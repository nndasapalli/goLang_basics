package main

import "fmt"

// main uses switch to select a message for the chosen option.
func main() {
	choice := 2
	// Go switches do not fall through to the next case by default.
	switch choice {
	case 1:
		fmt.Println("You selected option 1.")
	case 2:
		fmt.Println("You selected option 2.")
	case 3:
		fmt.Println("You selected option 3.")
	default:
		fmt.Println("Invalid selection.")
	}
}
