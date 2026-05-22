package main

import "fmt"

func main() {

	a := 100
	b := &a

	fmt.Printf("a: %d, b: %p\n", a, b)
}
