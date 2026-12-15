package main

import "fmt"

// main demonstrates integer and floating-point arithmetic.
func main() {
	// Integer values can be added, incremented, and divided.
	views1 := 1000
	views2 := 2000
	totalViews := views1 + views2

	likes := 10
	likes++
	averageViews := totalViews / 2

	fmt.Println("Likes:", likes)
	fmt.Println("Average Views:", averageViews)
	fmt.Println("Total Views:", totalViews)

	// Floating-point values retain fractional parts during arithmetic.
	rating1 := 4.5
	rating2 := 4.1
	averageRating := (rating1 + rating2) / 2

	fmt.Println("Rating 1:", rating1)
	fmt.Println("Rating 2:", rating2)
	fmt.Println("Average Rating:", averageRating)
}
