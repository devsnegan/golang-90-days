
package main

import (
	"fmt"
	"strings"
	"time"
)

// Day 30: Packages and Modules
//
// This program demonstrates:
// 1. Go package organization.
// 2. Standard library package imports.
// 3. Using functions from imported packages.
// 4. Basic string operations.
// 5. Working with the time package.

func main() {
	fmt.Println("Day 30: Packages and Modules")

	name := "golang"

	// strings package provides string manipulation functions.
	fmt.Println("Uppercase:", strings.ToUpper(name))
	fmt.Println("Lowercase:", strings.ToLower(name))

	// time package provides date and time functionality.
	fmt.Println("Current Time:", time.Now().Format(time.RFC3339))

	fmt.Println("Packages organize related code.")
	fmt.Println("Modules manage packages and dependencies.")
}
