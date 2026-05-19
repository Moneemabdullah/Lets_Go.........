package main

import (
	"fmt"
	"reflect"
)

func makeCoffee(coffeeType string) string {
	return "Here's your " + coffeeType + "!"
}

func main() {
	// var a string
	// a = "Hello, World!"

	// name := "Alice"
	// fmt.Println("Hello, " + name + "!")

	// var b int
	// b = 42

	// var name2 = "Bob"
	// fmt.Printf("Hello, %s!\n", name2)

	// fmt.Println(a, b)

	// var (
	// 	name string
	// 	age  int
	// )
	// name = "moneem"
	// age = 30
	// println(name, age)

	// const pi = 3.14
	// println("The value of pi is:", pi)

	// //variable naiming convention
	// var firstName string
	// var lastName string
	// firstName = "John"
	// lastName = "Doe"
	// println("Full Name:", firstName, lastName)

	// var price float32
	// price = 19.99
	// println("Price:", price)

	// var name string
	// name = "moneem"
	// var age int
	// age = 30
	// // fmt.Println(name)
	// rating := 4.322322

	// // fmt.Printf("Hello, %s!\nand i am %d years old.\ni have a rating of %.2f.\n", name, age, rating)

	// var str = fmt.Sprintf("Hello, %s!\nand i am %d years old.\ni have a rating of %.2f.\n", name, age, rating)

	// fmt.Println(str)

	//lets use function
	test := 100
	fmt.Println(reflect.TypeOf(test))

	fmt.Println(makeCoffee("latte"))

	//name return value

	coffee := makeCoffee("espresso")
	fmt.Println(coffee)

}
