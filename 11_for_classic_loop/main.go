package main

import "fmt"

func main() {
	for i := 0; i < 5; i++ {
		fmt.Println(i)
	}

	number := 10
	sum := 0
	for i := 1; i <= number; i++ {
		sum += i
	}
	fmt.Println("Sum of first", number, "numbers is:", sum)

}
