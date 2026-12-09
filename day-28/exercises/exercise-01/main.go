package main

import "fmt"

func main() {
	fmt.Println("Program started")

	defer fmt.Println("Deferred execution")

	fmt.Println("Program is running")
	fmt.Println("Program finished")
}
