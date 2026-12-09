package main

import (
	"fmt"
	"os"
)

func main() {
	file, err := os.Create("example.txt")
	if err != nil {
		fmt.Println("Error creating file:", err)
		return
	}

	defer func() {
		err := file.Close()
		if err != nil {
			fmt.Println("Error closing file:", err)
			return
		}

		fmt.Println("File closed successfully")
	}()

	_, err = file.WriteString("Learning defer in Go")
	if err != nil {
		fmt.Println("Error writing file:", err)
		return
	}

	fmt.Println("Data written successfully")
}
