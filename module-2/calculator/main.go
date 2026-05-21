package main

import "fmt"

func changeGrade(grade int) string {
	if grade >= 90 {
		return "A"
	} else if grade >= 80 {
		return "B"
	} else if grade >= 70 {
		return "C"
	} else if grade >= 60 {
		return "D"
	} else {
		return "F"
	}
}

func checkPassFail(grade int) string {
	if grade >= 60 {
		return "Pass"
	} else {
		return "Fail"
	}
}

func main() {

	for {

		var option int

		fmt.Println("\nWelcome to the program.")
		fmt.Println("Please select an option:")
		fmt.Println("1. Calculate Grade")
		fmt.Println("2. Check Pass/Fail Status")
		fmt.Println("3. Exit")

		fmt.Print("Enter your option: ")
		fmt.Scanf("%d", &option)

		switch option {

		case 1:
			fmt.Println("You have selected grade calculation")

			var grade int
			fmt.Print("Enter grade: ")
			fmt.Scanf("%d", &grade)

			result := changeGrade(grade)
			fmt.Printf("Your grade is: %s\n", result)

		case 2:
			fmt.Println("You have selected pass/fail status check")

			var grade int
			fmt.Print("Enter grade: ")
			fmt.Scanf("%d", &grade)

			result := checkPassFail(grade)
			fmt.Printf("Your status is: %s\n", result)

		case 3:
			fmt.Println("Exiting from this program...")
			return

		default:
			fmt.Println("Invalid option")
		}
	}
}
