package main

import "fmt"

type person struct {
	name string
	age  int
}

func main() {

	p1 := person{name: "Alice", age: 30}
	p2 := person{name: "Bob", age: 25}

	fmt.Printf("Person 1: Name: %s, Age: %d\n", p1.name, p1.age)
	fmt.Printf("Person 2: Name: %s, Age: %d\n", p2.name, p2.age)

}
