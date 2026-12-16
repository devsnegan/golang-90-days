
package main

import "fmt"

func createNumber() *int {
	number := 100

	return &number
}

func main() {
	ptr := createNumber()

	fmt.Println("Value:", *ptr)
	fmt.Println("Address:", ptr)

	*ptr = 500

	fmt.Println("Updated Value:", *ptr)
}
