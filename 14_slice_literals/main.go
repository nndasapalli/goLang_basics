package main

import "fmt"

// main demonstrates creating slices, checking their length and capacity, and appending elements.
func main() {

	// Slices are flexible views over arrays and are commonly used for sequences.
	// A slice literal creates a slice without specifying its length in the type.

	slice := []int{1, 2, 3, 4, 5}
	fmt.Println(slice) // Output: [1 2 3 4 5]

	// make creates a slice with the requested length and capacity.
	slice2 := make([]int, 3, 5)           // Create a slice with length 3 and capacity 5
	fmt.Println(slice2)                   // Output: [0 0 0]
	fmt.Println("Length:", len(slice2))   // Output: Length: 3
	fmt.Println("Capacity:", cap(slice2)) // Output: Capacity: 5

	// For a slice literal, length and capacity initially equal the number of elements.
	slice3 := []int{1, 2, 3, 4, 5}
	fmt.Println(slice3)                   // Output: [1 2 3 4 5]
	fmt.Println("Length:", len(slice3))   // Output: Length: 5
	fmt.Println("Capacity:", cap(slice3)) // Output: Capacity: 5

	// Slices can contain values of any element type, including strings.
	names := []string{"John", "Jane", "Bob"}
	fmt.Println(names)                         // Output: [John Jane Bob]
	fmt.Println(names[0], names[len(names)-1]) // Output: John Bob

	// The zero value of a slice is nil; append allocates storage when needed.
	var numbers []int
	numbers = append(numbers, 10)
	numbers = append(numbers, 20)
	numbers = append(numbers, 30, 40)
	numbers = append(numbers, slice3...) // ... expands slice3 into individual arguments.

	fmt.Println("Slice elements:", numbers)

	// A slice literal starts with length and capacity equal to its element count.
	numbersFromLiteral := []int{1, 2, 3, 4, 5}
	fmt.Println("Numbers:", numbersFromLiteral)
	fmt.Println("Length:", len(numbersFromLiteral))
	fmt.Println("Capacity:", cap(numbersFromLiteral))

	// The length determines the number of elements available for indexing.
	friends := make([]string, 3, 5)
	friends[0] = "John"
	friends[1] = "Jane"
	friends[2] = "Doe"
	fmt.Println("Friends:", friends)
	fmt.Println("Length:", len(friends))
	fmt.Println("Capacity:", cap(friends))

	// Appending past the current capacity may allocate a larger backing array.
	friends = append(friends, "Smith", "Johnson", "Williams")
	fmt.Println("Friends after append:", friends)
	fmt.Println("Length after append:", len(friends))
	fmt.Println("Capacity after append:", cap(friends))

	moreFriends := []string{"Alice", "Bob", "Charlie"}
	// The ... operator appends every element from moreFriends.
	friends = append(friends, moreFriends...)
	fmt.Println("Friends after appending moreFriends:", friends)
}
