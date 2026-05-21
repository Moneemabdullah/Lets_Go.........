package main

// IIFE (Immediately Invoked Function Expression) in Go is not a common pattern as it is in JavaScript, but you can achieve a similar effect using an anonymous function. Here's an example of how to create and immediately invoke an anonymous function in Go:

// annonymous function that is immediately invoked

func main() {
	data := func() {
		println("This is an immediately invoked function in Go!")
	}
	data()

	func(data string) {
		println("This is another immediately invoked function in Go!", data)
	}("Hello, Go!")
}
