package main

import (
	"errors"
	"fmt"
)

type User struct {
	ID   int
	Name string
}

func FindUser(id int) (User, error) {
	if id != 101 {
		return User{}, errors.New("user not found")
	}

	return User{
		ID:   101,
		Name: "Snegan",
	}, nil
}

func main() {
	user, err := FindUser(101)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("User:", user.Name)
}