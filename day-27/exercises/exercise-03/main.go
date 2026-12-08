
package main

import "fmt"

type UserNotFoundError struct {
	UserID int
}

func (e UserNotFoundError) Error() string {
	return fmt.Sprintf("User with ID %d not found", e.UserID)
}

func FindUser(id int) error {
	return UserNotFoundError{
		UserID: id,
	}
}

func main() {
	err := FindUser(101)

	if err != nil {
		fmt.Println("Error:", err)

		if userErr, ok := err.(UserNotFoundError); ok {
			fmt.Println("Requested User ID:", userErr.UserID)
		}
	}
}
