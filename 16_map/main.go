package main

import "fmt"

// main demonstrates map literals, make, updates, and deletion.
func main() {
	// A map literal initializes key-value pairs; map iteration order is unspecified.
	ages := map[string]int{
		"Alice":   30,
		"Bob":     25,
		"Charlie": 35,
	}

	fmt.Println("Ages:", ages)
	fmt.Println("Alice's age:", ages["Alice"])
	fmt.Println("Length of map:", len(ages))

	// make creates an empty, writable map.
	scores := make(map[string]int)
	fmt.Println("Scores:", scores)
	fmt.Println("Length of scores map:", len(scores))

	// Assigning to a key inserts it or replaces its current value.
	scores["Alice"] = 90
	scores["Bob"] = 85
	fmt.Println("Scores after adding values:", scores)
	fmt.Println("Length of scores map after adding values:", len(scores))

	users := map[string]string{
		"user1": "Alice",
		"user2": "Bob",
		"user3": "Charlie",
		"user4": "David",
	}

	fmt.Println("Users:", users)
	// delete removes a key; deleting a key that is absent is safe.
	delete(users, "user2")
	fmt.Println("Users after deleting user2:", users)

	delete(users, "user2")
	fmt.Println("Users after deleting a non-existing user2:", users)
}
