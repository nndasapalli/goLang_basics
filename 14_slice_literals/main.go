package main

import "fmt"

func main() {

	// slices are are most common collection type in Go. They are built on top of arrays and provide a more powerful interface to work with sequences of data.
	// slice literals are a way to create slices in Go. They are similar to array literals, but they do not require a length to be specified.

	// Here is an example of a slice literal:
	slice := []int{1, 2, 3, 4, 5}
	fmt.Println(slice) // Output: [1 2 3 4 5]

	// You can also create a slice literal with a specific length and capacity:
	slice2 := make([]int, 3, 5)           // Create a slice with length 3 and capacity 5
	fmt.Println(slice2)                   // Output: [0 0 0]
	fmt.Println("Length:", len(slice2))   // Output: Length: 3
	fmt.Println("Capacity:", cap(slice2)) // Output: Capacity: 5

	// You can also create a slice literal with a specific length and capacity using the following syntax:
	slice3 := []int{1, 2, 3, 4, 5}
	fmt.Println(slice3)                   // Output: [1 2 3 4 5]
	fmt.Println("Length:", len(slice3))   // Output: Length: 5
	fmt.Println("Capacity:", cap(slice3)) // Output: Capacity: 5

	// Another example of a slice literal is a slice of strings:
	names := []string{"John", "Jane", "Bob"}
	fmt.Println(names)                         // Output: [John Jane Bob]
	fmt.Println(names[0], names[len(names)-1]) // Output: John Bob

	var numbers []int                    // Declare a slice of integers
	numbers = append(numbers, 10)        // Append a value to the slice
	numbers = append(numbers, 20)        // Append another value to the slice
	numbers = append(numbers, 30, 40)    // Append multiple values to the slice
	numbers = append(numbers, slice3...) // Append all elements from another slice

	fmt.Println("Slice elements:", numbers)

}
