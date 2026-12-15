
package main

import (
	"fmt"
	"runtime/debug"
)

// Exercise 04: Go Modules
//
// Demonstrates how to inspect module build information.
// Also introduces important Go module commands.

func main() {
	fmt.Println("Exercise 04: Go Modules")

	info, ok := debug.ReadBuildInfo()
	if !ok {
		fmt.Println("Build information unavailable")
		return
	}

	fmt.Println("Go Version:", info.GoVersion)
	fmt.Println("Module Path:", info.Main.Path)

	fmt.Println("\nImportant Go Commands:")
	fmt.Println("go mod init")
	fmt.Println("go mod tidy")
	fmt.Println("go mod download")
	fmt.Println("go mod verify")
	fmt.Println("go list -m all")
	fmt.Println("go list ./...")
}
