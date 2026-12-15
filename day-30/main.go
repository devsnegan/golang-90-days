package main

import (
	"fmt"
	"strings"
	"time"
)

func main() {
	fmt.Println("================================")
	fmt.Println("DAY 30: PACKAGES AND MODULES")
	fmt.Println("================================")

	name := "golang"

	fmt.Println("\nString Operations")
	fmt.Println("Original:", name)
	fmt.Println("Uppercase:", strings.ToUpper(name))
	fmt.Println("Lowercase:", strings.ToLower(name))

	fmt.Println("\nCurrent Date and Time")
	fmt.Println(time.Now().Format(time.RFC3339))

	fmt.Println("\nPackage Concepts")
	fmt.Println("1. Packages organize related code.")
	fmt.Println("2. Modules manage packages and dependencies.")
	fmt.Println("3. Exported identifiers start with uppercase.")
	fmt.Println("4. Unexported identifiers start with lowercase.")
}
