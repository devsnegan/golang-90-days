
package main

import "fmt"

func main() {
	a := 20
	b := 10

	fmt.Println("Calculator Operations")
	fmt.Println("---------------------")

	fmt.Println("Addition:", Add(a, b))
	fmt.Println("Subtraction:", Subtract(a, b))
	fmt.Println("Multiplication:", Multiply(a, b))
}
