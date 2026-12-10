package main

import "fmt"

func process() {
	defer fmt.Println("Deferred function executed")

	fmt.Println("Processing started")

	panic("processing failed")

	fmt.Println("Processing completed")
}

func main() {
	fmt.Println("Application started")

	process()

	fmt.Println("Application completed")
}