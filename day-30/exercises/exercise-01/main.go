
package main

import "fmt"

// Exercise 01: Multiple Files in the Same Package
//
// Demonstrates how multiple Go files can belong to
// the same package and share functions.

func main() {
	fmt.Println("Exercise 01: Package Fundamentals")

	fmt.Println("Addition:", add(10, 20))
	fmt.Println("Subtraction:", subtract(20, 10))
	fmt.Println("Multiplication:", multiply(10, 20))
}

func add(a, b int) int {
	return a + b
}

func subtract(a, b int) int {
	return a - b
}

func multiply(a, b int) int {
	return a * b
}

