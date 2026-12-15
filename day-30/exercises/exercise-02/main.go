
package main

import "fmt"

// Exercise 02: Custom Packages
//
// Demonstrates how reusable functionality can be
// organized into package-level functions.
//
// These functions are in the same package here;
// a separate package would require its own directory.

func main() {
	fmt.Println("Exercise 02: Custom Package Concepts")

	fmt.Println("Addition:", Add(10, 20))
	fmt.Println("Subtraction:", Subtract(20, 10))
	fmt.Println("Multiplication:", Multiply(10, 20))
}

func Add(a, b int) int {
	return a + b
}

func Subtract(a, b int) int {
	return a - b
}

func Multiply(a, b int) int {
	return a * b
}
