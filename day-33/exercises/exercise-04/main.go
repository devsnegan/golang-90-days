
package main

import "fmt"

type Employee struct {
	ID     int
	Name   string
	Salary float64
}

// createEmployee returns a pointer to an Employee.
func createEmployee() *Employee {
	employee := Employee{
		ID:     101,
		Name:   "Arun",
		Salary: 45000,
	}

	// Return the address of the struct.
	return &employee
}

// calculateSalary uses a local Employee value.
func calculateSalary() float64 {
	employee := Employee{
		ID:     102,
		Name:   "Kumar",
		Salary: 50000,
	}

	// Only return the salary value.
	return employee.Salary
}

func main() {
	// Get the employee pointer.
	employee := createEmployee()

	fmt.Println("=== Employee Details ===")
	fmt.Printf("ID: %d\n", employee.ID)
	fmt.Printf("Name: %s\n", employee.Name)
	fmt.Printf("Salary: %.2f\n", employee.Salary)

	// Update the employee using the pointer.
	employee.Salary = 60000

	fmt.Println("\nUpdated salary:", employee.Salary)

	// Call a function that returns only a value.
	salary := calculateSalary()
	fmt.Println("\nCalculated salary:", salary)
}
