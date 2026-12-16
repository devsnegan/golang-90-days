
package main

import "fmt"

func main() {
	number := 100

	ptr := &number

	fmt.Println("Before Modification")
	fmt.Println("Number:", number)
	fmt.Println("Pointer:", ptr)
	fmt.Println("Pointer Value:", *ptr)

	*ptr = 200

	fmt.Println("\nAfter Modification")
	fmt.Println("Number:", number)
	fmt.Println("Pointer Value:", *ptr)
}
