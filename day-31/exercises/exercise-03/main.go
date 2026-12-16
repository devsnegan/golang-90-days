
package main

import "fmt"

func main() {
	number := 50

	ptr1 := &number
	ptr2 := &number

	fmt.Println("Original Value:", number)

	fmt.Println("Pointer 1:", ptr1)
	fmt.Println("Pointer 2:", ptr2)

	fmt.Println("Pointer 1 Value:", *ptr1)
	fmt.Println("Pointer 2 Value:", *ptr2)

	*ptr1 = 100

	fmt.Println("\nAfter modifying through Pointer 1")

	fmt.Println("Number:", number)
	fmt.Println("Pointer 1 Value:", *ptr1)
	fmt.Println("Pointer 2 Value:", *ptr2)
}
