package main

import "fmt"

func main() {
	employees := []string{"Alice", "Bob", "Charlie", "David", "Eve"}
	salary := []int{50000, 60000, 55000, 70000, 65000}

	slice := employees[1:4] // Create a slice from index 1 to 3 (Bob, Charlie, David)

	// Modify the slice
	slice[0] = "Bob Jr." // This will modify the original array as well

	// Print the original slice
	fmt.Println("Original slice:")
	for i, employee := range employees {
		fmt.Printf("%d: %s\n", i, employee)
		fmt.Printf("%d: %d\n", i, salary[i])
	}

	fmt.Println(len(slice))
	fmt.Println(cap(slice))
	fmt.Println(slice)
}
