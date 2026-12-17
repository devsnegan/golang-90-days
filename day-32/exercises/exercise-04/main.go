
package main

import "fmt"

type Employee struct {
	ID     int
	Name   string
	Salary float64
}

func createEmployee() *Employee {
	employee := Employee{
		ID:     101,
		Name:   "Arun",
		Salary: 45000,
	}

	return &employee
}

func createValue() *int {
	value := 500
	return &value
}

func main() {
	employee := createEmployee()
	value := createValue()

	fmt.Println("Employee details")
	fmt.Println("ID:", employee.ID)
	fmt.Println("Name:", employee.Name)
	fmt.Println("Salary:", employee.Salary)

	fmt.Println("\nInteger value:", *value)
}
