
package main

import "fmt"

func calculate(number int) {
	result := number * number

	fmt.Println("Input:", number)
	fmt.Println("Result:", result)
	fmt.Printf("Address of result: %p\n", &result)
	fmt.Println("--------------------")
}

func main() {
	calculate(5)
	calculate(10)
	calculate(15)
}
