package main

import "fmt"

func main() {
	choice := 2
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
