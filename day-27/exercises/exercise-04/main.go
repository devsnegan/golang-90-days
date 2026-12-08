
package main

import "fmt"

type AppError struct {
	Code    string
	Message string
}

func (e AppError) Error() string {
	return e.Message
}

func ProcessRequest() error {
	return AppError{
		Code:    "INVALID_DATA",
		Message: "Data validation failed",
	}
}

func main() {
	err := ProcessRequest()

	if err != nil {
		fmt.Println("Error:", err)

		if appErr, ok := err.(AppError); ok {
			fmt.Println("Code:", appErr.Code)
			fmt.Println("Message:", appErr.Message)
		}
	}
}
