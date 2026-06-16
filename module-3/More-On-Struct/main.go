package main

import "fmt"

// type User struct {
// 	name       string
// 	age        int
// 	isLoggedIn bool

// 	greet func(x string)
// }

type user struct {
	name       string
	age        int
	isLoggedIn bool
}

func main() {

	// user1 := User{
	// 	name:       "Alice",
	// 	age:        30,
	// 	isLoggedIn: false,
	// }

	// user1.greet = func(x string) {
	// 	fmt.Printf("Hello, %s! Welcome back.\n", x)
	// }

	// fmt.Println(user1.name, user1.age, user1.isLoggedIn)
	// user1.greet(user1.name)

	user1 := user{
		name:       "Alice",
		age:        30,
		isLoggedIn: false,
	}

	// user2 := user{
	// 	name:       "Bob",
	// 	age:        25,
	// 	isLoggedIn: true,
	// }

	// fmt.Println(user1.name, user1.age, user1.isLoggedIn)
	user1.greet()
	// user2.greet()
	user1.login("password123")
	user1.printInfo()
	user1.logout()
	user1.printInfo()

}

// reciver function => a function that is associated with a struct and can access its fields and methods. It allows us to define behavior for our struct types, making them more versatile and powerful.

func (u *user) login(password string) {

	if password != "password123" {
		fmt.Println("Invalid password.")
		return
	}

	u.isLoggedIn = true

	fmt.Printf("%s has logged in.\n", u.name)
}

func (u user) greet() {
	fmt.Printf("Hello, %s! Welcome back.\n", u.name)
}

func (u *user) logout() {
	u.isLoggedIn = false
	fmt.Printf("%s has logged out.\n", u.name)
}

func (u user) printInfo() {
	fmt.Printf("%+v\n", u)
}
