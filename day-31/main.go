package main

import "fmt"

func main() {
	// Declare a variable
	age := 25

	// Get the memory address
	address := &age

	fmt.Println("Memory Basics in Go")
	fmt.Println("--------------------")

	// Print the variable value
	fmt.Println("Age:", age)

	// Print the variable address
	fmt.Println("Memory Address:", address)

	// Access the value using a pointer
	fmt.Println("Value through Pointer:", *address)

	// Modify the original value using pointer
	*address = 30

	fmt.Println("\nAfter modifying through pointer:")
	fmt.Println("Updated Age:", age)
	fmt.Println("Updated Pointer Value:", *address)
}
