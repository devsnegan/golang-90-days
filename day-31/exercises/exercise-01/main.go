
package main

import "fmt"

func main() {
	name := "Snegan"
	age := 25
	salary := 45000.50
	isDeveloper := true

	fmt.Println("Variable Memory Experiment")
	fmt.Println("--------------------------")

	fmt.Println("Name:", name)
	fmt.Println("Name Address:", &name)

	fmt.Println("\nAge:", age)
	fmt.Println("Age Address:", &age)

	fmt.Println("\nSalary:", salary)
	fmt.Println("Salary Address:", &salary)

	fmt.Println("\nIs Developer:", isDeveloper)
	fmt.Println("Developer Address:", &isDeveloper)
}
