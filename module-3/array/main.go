package main

import "fmt"

func main() {
	employees := []string{"Alice", "Bob", "Charlie", "David", "Eve"}
	salary := [5]int{50000, 60000, 55000, 70000, 65000}

	// Print the original array
	fmt.Println("Original array:")
	for i, employee := range employees {
		fmt.Printf("%d: %s\n", i, employee)
		fmt.Printf("%d: %d\n", i, salary[i])
	}

}
