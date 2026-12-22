
package main

import "fmt"

// Global pointer variable.
var globalPointer *int

// createNumber creates a value and stores its address globally.
func createNumber() {
	number := 500

	// Store the address in a global variable.
	globalPointer = &number

	fmt.Println("Inside createNumber():", number)
}

func main() {
	// Create the number and assign its address globally.
	createNumber()

	// Access the value after createNumber() returns.
	fmt.Println("\nOutside createNumber():", *globalPointer)

	// Modify the value through the global pointer.
	*globalPointer = 750

	fmt.Println("Updated global value:", *globalPointer)
}
 