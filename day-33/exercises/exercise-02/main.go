
package main

import "fmt"

// createNumber creates an integer and returns its address.
func createNumber() *int {
	number := 100

	// Return the address of the local variable.
	return &number
}

func main() {
	// Receive the pointer returned by createNumber().
	result := createNumber()

	// Dereference the pointer to read the value.
	fmt.Println("Original value:", *result)

	// Modify the original value using the pointer.
	*result = 250

	fmt.Println("Updated value:", *result)

	// Display the memory address.
	fmt.Printf("Memory address: %p\n", result)
}
