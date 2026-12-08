
package main

import (
	"errors"
	"fmt"
)

type DatabaseError struct {
	Operation string
	Message   string
}

func (e DatabaseError) Error() string {
	return e.Operation + ": " + e.Message
}

func QueryDatabase() error {
	dbErr := DatabaseError{
		Operation: "SELECT",
		Message:   "Database connection failed",
	}

	return fmt.Errorf("repository error: %w", dbErr)
}

func main() {
	err := QueryDatabase()

	if err != nil {
		fmt.Println("Error:", err)

		var dbErr DatabaseError

		if errors.As(err, &dbErr) {
			fmt.Println("Operation:", dbErr.Operation)
			fmt.Println("Message:", dbErr.Message)
		}
	}
}
