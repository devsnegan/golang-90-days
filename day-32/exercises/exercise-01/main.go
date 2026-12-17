
package main

import "fmt"

func third() {
	fmt.Println("Inside third()")
}

func second() {
	fmt.Println("Inside second() - calling third()")
	third()
	fmt.Println("Returning from second()")
}

func first() {
	fmt.Println("Inside first() - calling second()")
	second()
	fmt.Println("Returning from first()")
}

func createNumber() *int {
	number := 100
	return &number
}

func main() {
	fmt.Println("=== Function Call Stack ===")
	first()

	fmt.Println("\n=== Pointer Returned From Function ===")
	value := createNumber()
	fmt.Println("Value:", *value)
	fmt.Printf("Address: %p\n", value)

	*value = 200
	fmt.Println("Updated value:", *value)
}
