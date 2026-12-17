
package main

import "fmt"

func createNumber() *int {
	number := 50

	fmt.Println("Inside createNumber")
	fmt.Println("Number:", number)
	fmt.Printf("Address: %p\n", &number)

	return &number
}

func main() {
	fmt.Println("Calling createNumber")

	result := createNumber()

	fmt.Println("\nBack inside main")
	fmt.Println("Value:", *result)
	fmt.Printf("Pointer: %p\n", result)

	*result = 100

	fmt.Println("Updated value:", *result)
}
