package main

import "fmt"

func process() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Recovered from panic:", r)
		}
	}()

	fmt.Println("Processing started")

	panic("unexpected processing error")

	fmt.Println("Processing completed")
}

func main() {
	fmt.Println("Application started")

	process()

	fmt.Println("Application continues")

	fmt.Println("Application completed")
}