
package main

import "fmt"

// calculate uses a local variable.
// The value is only needed inside this function.
func calculate() int {
	number := 100

	fmt.Println("Inside calculate()")
	fmt.Println("Number:", number)

	return number * 2
}

// createNumber returns a pointer to a local variable.
// The compiler's escape analysis determines whether
// the variable needs heap allocation.
func createNumber() *int {
	number := 200

	fmt.Println("\nInside createNumber()")
	fmt.Println("Number:", number)

	return &number
}

// pointerInsideFunction creates and uses a pointer
// without allowing it to escape from this function.
func pointerInsideFunction() int {
	number := 300

	// Get the address of number.
	pointer := &number

	// Dereference the pointer and return the value.
	return *pointer
}

func main() {
	fmt.Println("=== Escape Analysis in Go ===")

	// Example 1: Local variable
	result := calculate()
	fmt.Println("Calculate result:", result)

	// Example 2: Returning a pointer
	numberPointer := createNumber()
	fmt.Println("Returned pointer value:", *numberPointer)

	// Modify the value using the pointer.
	*numberPointer = 500
	fmt.Println("Updated pointer value:", *numberPointer)

	// Example 3: Pointer used inside a function
	value := pointerInsideFunction()
	fmt.Println("\nPointer inside function result:", value)
}
