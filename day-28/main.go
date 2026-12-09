package main

import "fmt"

func main() {
	fmt.Println("Understanding defer in Go")

	x := 10

	defer fmt.Println("Deferred value:", x)

	x = 20

	fmt.Println("Current value:", x)
}
