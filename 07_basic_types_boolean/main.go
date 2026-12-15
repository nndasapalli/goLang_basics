package main

import "fmt"

// main demonstrates boolean values, logical operators, and comparisons.
func main() {
	isLogged := true
	isAdmin := false
	hasSubscription := true

	fmt.Println("Is Logged In:", isLogged)
	fmt.Println("Is Admin:", isAdmin)
	fmt.Println("Has Subscription:", hasSubscription)

	// && is true only when both conditions are true.
	canOpenDashboard := isLogged && hasSubscription

	// || is true when either side is true; parentheses make the grouping clear.
	canAccessAdminPanel := isAdmin || (isLogged && hasSubscription)

	fmt.Println("Can Open Dashboard:", canOpenDashboard)
	fmt.Println("Can Access Admin Panel:", canAccessAdminPanel)

	age := 20
	// A comparison expression evaluates to a bool.
	isAdult := age >= 18
	fmt.Println("Is Adult:", isAdult)

}
