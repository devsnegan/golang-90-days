
package main

import "fmt"

type AgeError struct {
	Age     int
	Message string
}

func (e AgeError) Error() string {
	return e.Message
}

func ValidateAge(age int) error {
	if age < 18 {
		return AgeError{
			Age:     age,
			Message: "Age must be 18 or above",
		}
	}

	return nil
}

func main() {
	err := ValidateAge(16)

	if err != nil {
		fmt.Println("Error:", err)

		if ageErr, ok := err.(AgeError); ok {
			fmt.Println("Invalid Age:", ageErr.Age)
		}
	}
}
