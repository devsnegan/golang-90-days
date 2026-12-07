package main

import (
	"errors"
	"fmt"
)

func ValidateAge(age int) error {
	if age < 18 {
		return errors.New("age must be 18 or above")
	}

	return nil
}

func main() {
	err := ValidateAge(16)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Age is valid")
}