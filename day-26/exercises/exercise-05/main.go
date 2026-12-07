package main

import (
	"errors"
	"fmt"
)

func GetUserFromDB(id int) (string, error) {
	if id != 101 {
		return "", errors.New("user not found in database")
	}

	return "Snegan", nil
}

func GetUserService(id int) (string, error) {
	name, err := GetUserFromDB(id)

	if err != nil {
		return "", err
	}

	return name, nil
}

func GetUserHandler(id int) {
	name, err := GetUserService(id)

	if err != nil {
		fmt.Println("Handler error:", err)
		return
	}

	fmt.Println("User:", name)
}

func main() {
	GetUserHandler(999)
}
