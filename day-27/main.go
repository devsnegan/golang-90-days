package main

import "fmt"

type AppError struct {
	Code    int
	Message string
}

func (e AppError) Error() string {
	return e.Message
}

func ValidateRequest(code int, message string) error {
	return AppError{
		Code:    code,
		Message: message,
	}
}

func main() {
	err := ValidateRequest(400, "Invalid request")

	if err != nil {
		fmt.Println("Error:", err)

		// Explicitly call the Error method.
		fmt.Println("Message:", err.Error())

		// Extract the custom error using type assertion.
		if appErr, ok := err.(AppError); ok {
			fmt.Println("Code:", appErr.Code)
			fmt.Println("Custom Message:", appErr.Message)
		}
	}
}
