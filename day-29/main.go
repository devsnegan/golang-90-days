package main

import (
	"errors"
	"fmt"
)

func demonstratePanic() {
	fmt.Println("Inside demonstratePanic")

	panic("something went wrong")

	fmt.Println("This line will not execute")
}

func demonstrateRecover() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Recovered from panic:", r)
		}
	}()

	fmt.Println("Starting recover example")
	panic("unexpected failure")

	fmt.Println("This line will not execute")
}

func divide(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("cannot divide by zero")
	}

	return a / b, nil
}

func main() {
	fmt.Println("===== Panic and Recover in Go =====")

	fmt.Println("\n1. Demonstrating panic and recover")
	demonstrateRecover()

	fmt.Println("\n2. Demonstrating error handling")
	result, err := divide(10, 0)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Result:", result)
	}

	fmt.Println("\n3. Application continues after recovery")
	fmt.Println("Main function completed")
}