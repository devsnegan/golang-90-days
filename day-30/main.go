package main

import (
	"fmt"
	"strings"
	"time"
)

func main() {
	fmt.Println("Day 30: Packages and Modules")

	name := "golang"

	fmt.Println("Original:", name)
	fmt.Println("Uppercase:", strings.ToUpper(name))
	fmt.Println("Lowercase:", strings.ToLower(name))

	fmt.Println("Current time:", time.Now().Format(time.RFC3339))

	fmt.Println("Packages help organize and reuse code.")
}
