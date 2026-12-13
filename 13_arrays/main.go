package main

import "fmt"

func main() {
	var numbers [5]int // Declare an array of integers with a size of 5

	// Assign values to the array
	numbers[0] = 10
	numbers[1] = 20
	numbers[2] = 30
	numbers[3] = 40
	numbers[4] = 50

	// Print the entire array
	fmt.Println("Array elements:", numbers)

	// Print the array elements
	for i := 0; i < len(numbers); i++ {
		fmt.Printf("Element at index %d: %d\n", i, numbers[i])
	}

	var names [4]string // Declare an array of strings with a size of 4

	// Assign values to the array
	names[0] = "GO"
	names[1] = "Programming"
	names[2] = "Lanuage"

	// Print the entire array
	fmt.Println("Array elements:", names)

	// Print the array elements
	for i := 0; i < len(names); i++ {
		fmt.Printf("%s", names[i]+" ")
	}

	// Array literals
	numbers2 := [5]int{1, 2, 3, 4, 5}
	fmt.Println("Array elements:", numbers2)
	fmt.Println("Length of numbers2:", len(numbers2))

}
