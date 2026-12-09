package main

import "fmt"

func main() {
	defer fmt.Println("First defer")
	defer fmt.Println("Second defer")
	defer fmt.Println("Third defer")
	defer fmt.Println("Fourth defer")

	fmt.Println("Main function executed")
}
