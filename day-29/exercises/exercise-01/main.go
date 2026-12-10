package main

import "fmt"

func calculate() {
	fmt.Println("Calculation started")

	panic("calculation failed")

	fmt.Println("Calculation completed")
}

func main() {
	fmt.Println("Application started")

	calculate()

	fmt.Println("Application completed")
}