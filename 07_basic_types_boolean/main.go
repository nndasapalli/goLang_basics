package main

import "fmt"

func main() {
	isLogged := true
	isAdmin := false
	hasSubscription := true

	fmt.Println("Is Logged In:", isLogged)
	fmt.Println("Is Admin:", isAdmin)
	fmt.Println("Has Subscription:", hasSubscription)

	canOpenDashboard := isLogged && hasSubscription

	canAccessAdminPanel := isAdmin || (isLogged && hasSubscription)

	fmt.Println("Can Open Dashboard:", canOpenDashboard)
	fmt.Println("Can Access Admin Panel:", canAccessAdminPanel)

	age := 20
	isAdult := age >= 18
	fmt.Println("Is Adult:", isAdult)

}
