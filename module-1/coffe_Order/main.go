package main

import (
	"fmt"
)

func makeCoffee(coffeeType string, customerName string, price int) string {
	return "Here's your " + coffeeType + ", " + customerName + "!" + " That'll be $" + fmt.Sprint(price) + "."
}

func main() {
	var (
		name      string
		coffeType string
	)
	name = "moneem"
	coffeType = "Latte"
	println(makeCoffee(coffeType, name, 500))
}
