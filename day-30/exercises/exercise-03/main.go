
package main

import "fmt"

// Exercise 03: Exported and Unexported Identifiers
//
// Uppercase identifiers are exported.
// Lowercase identifiers are unexported.
//
// Both identifiers are accessible here because
// they belong to the same package.

type Student struct {
	Name string
	Age  int
}

func GetStudentName(s Student) string {
	return s.Name
}

func getStudentAge(s Student) int {
	return s.Age
}

func main() {
	fmt.Println("Exercise 03: Identifier Visibility")

	student := Student{
		Name: "Snegan",
		Age:  22,
	}

	fmt.Println("Student Name:", GetStudentName(student))
	fmt.Println("Student Age:", getStudentAge(student))
}
