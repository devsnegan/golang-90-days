package main

import "fmt"

func main() {
	x := 10

	defer fmt.Println("Deferred argument:", x)

	x = 20

	fmt.Println("Current value:", x)
}
