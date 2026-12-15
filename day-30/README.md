# Day 30: Packages and Modules

## Overview

Today, we learn how Go organizes code using **packages and modules**.

Packages help us organize related Go source files, while modules help us manage a complete Go project and its dependencies.

These concepts are important when building maintainable applications, reusable libraries, and production-level backend services.

## Learning Objectives

By the end of this lesson, you should understand:

1. What a Go package is.
2. What a Go module is.
3. The purpose of `package main`.
4. How multiple files work inside one package.
5. Exported and unexported identifiers.
6. How to create and import custom packages.
7. The purpose of `go.mod` and `go.sum`.
8. Essential Go module commands.
9. How production Go projects organize packages.

---

## 1. What Is a Package?

A package is a way to organize related Go source code.

It can contain:

- Functions
- Variables
- Constants
- Structs
- Interfaces
- Methods

Example:

```go
package main

import "fmt"

func greet() {
    fmt.Println("Hello, Go!")
}

func main() {
    greet()
}
```

The first line declares the package name.

```go
package main
```

Every Go source file must declare a package.

## 2. What Is `package main`?

Go has a special package named `main`.

When a package is declared as `main` and contains a `main()` function, it becomes an executable program.

Example:

```go
package main

import "fmt"

func main() {
    fmt.Println("Go application started")
}
```

Run it:

```bash
go run main.go
```

Important:

- `package main` is used to build executable programs.
- `main()` is the entry point of the executable.
- Other package names are commonly used for reusable code.

## 3. Multiple Files Inside One Package

Multiple Go files in the same directory can belong to the same package.

For example:

```text
calculator/
├── main.go
└── calculator.go
```

`calculator.go`:

```go
package main

func Add(a, b int) int {
    return a + b
}
```

`main.go`:

```go
package main

import "fmt"

func main() {
    result := Add(10, 20)
    fmt.Println(result)
}
```

Both files belong to the same package, so `main.go` can call `Add()` directly.

Run from the directory:

```bash
go run .
```

Remember: files in the same directory normally belong to the same package. They do not need to import each other.

## 4. Exported and Unexported Identifiers

Go controls visibility using the first letter of an identifier.

### Exported

An identifier beginning with an uppercase letter can be accessed from another package.

```go
func Add(a, b int) int {
    return a + b
}
```

### Unexported

An identifier beginning with a lowercase letter can only be accessed within its own package.

```go
func subtract(a, b int) int {
    return a - b
}
```

The same naming rule applies to:

- Functions
- Variables
- Constants
- Types
- Struct fields

Example:

```go
type Account struct {
    Owner   string
    balance float64
}
```

Here:
- `Account` is exported.
- `Owner` is exported.
- `balance` is unexported.

This allows packages to expose only the functionality they want other packages to use.

## 5. What Is a Go Module?

A module is a collection of related Go packages managed together.

A Go module usually has a `go.mod` file at its root.

Example:

```text
myproject/
├── go.mod
├── main.go
├── calculator/
│   └── calculator.go
└── user/
    └── user.go
```

The module groups the project's packages and manages their dependencies.

## 6. Understanding go.mod

The `go.mod` file defines the module path and Go version, and records required dependencies.

Example:

```go
module github.com/example/myproject

go 1.25
```

Explanation:

- `module`: identifies the module.
- `go`: specifies the Go language version compatibility baseline used by the module.

Your repository already has a root `go.mod`. Do not initialize another module inside `day-30`.

Check your module path:

```bash
go list -m
```

## 7. Understanding go.sum

The `go.sum` file stores cryptographic checksums for module versions and their `go.mod` files.

It helps Go verify that downloaded dependencies match the expected content.

Important:

- `go.mod` describes module requirements.
- `go.sum` records checksums used for verification.
- `go.sum` is not simply a list of dependencies.

## 8. Creating and Importing a Custom Package

A real custom package can be organized in a separate directory.

Example project structure:

```text
myproject/
├── go.mod
├── main.go
└── calculator/
    └── calculator.go
```

`calculator/calculator.go`:

```go
package calculator

func Add(a, b int) int {
    return a + b
}
```

`main.go`:

```go
package main

import (
    "fmt"

    "github.com/example/myproject/calculator"
)

func main() {
    result := calculator.Add(10, 20)
    fmt.Println(result)
}
```

Replace the import path with your actual module path.

The package name is `calculator`, and the imported package is accessed using that package name.

## 9. Package vs Module

| Package | Module |
|---|---|
| Organizes related Go code | Organizes related packages |
| Declared in Go files | Defined by `go.mod` |
| Usually maps to a directory | Usually has a module root |
| Can contain multiple Go files | Can contain multiple packages |
| Supports code reuse | Supports dependency management |

## 10. Important Go Module Commands

| Command | Purpose |
|---|---|
| `go mod init` | Creates a new module |
| `go mod tidy` | Adds missing and removes unused module requirements |
| `go get` | Adds or updates a dependency |
| `go mod download` | Downloads required modules |
| `go mod verify` | Verifies downloaded module contents |
| `go list -m` | Displays the current module |
| `go list -m all` | Lists the module dependency graph |
| `go list ./...` | Lists packages in the current module |

Do not run `go mod init` again in this repository because the root module already exists.

## 11. Real-World Backend Project Structure

A Go backend project may use a structure like this:

```text
my-service/
├── go.mod
├── go.sum
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── user/
│   ├── auth/
│   └── booking/
├── pkg/
│   └── logger/
└── configs/
```

Possible responsibilities:

- `cmd/`: application entry points.
- `internal/`: application-specific packages that should not be imported by other modules.
- `pkg/`: reusable packages intended for external use.
- `configs/`: configuration files.

This is one common project layout, not a mandatory Go standard.

## 12. Common Mistakes

1. Forgetting the package declaration.
2. Trying to access an unexported identifier from another package.
3. Using the wrong module import path.
4. Creating unnecessary nested modules.
5. Forgetting to run `gofmt`.
6. Confusing a package with a module.
7. Assuming `go.sum` is the dependency list.
8. Trying to execute every package using `go run ./...`.

---

## 13. Day 30 Practice Exercises

Complete all five exercises.

### Exercise 01: Package Basics

**Goal:** Understand package declarations and the `main()` entry point.

Tasks:
1. Create a simple executable program.
2. Declare `package main`.
3. Create a function called `displayMessage()`.
4. Call the function from `main()`.
5. Print a welcome message.

Expected output:

```text
Welcome to Go Packages
Learning Day 30
```

### Exercise 02: Package Organization

**Goal:** Understand how related functionality can be grouped.

Tasks:
1. Create a calculator program.
2. Implement addition.
3. Implement subtraction.
4. Implement multiplication.
5. Implement division.
6. Display all results.

Expected output:

```text
Addition: 30
Subtraction: 10
Multiplication: 200
Division: 2
```

Note: This exercise is a standalone single-file program. A true separate custom package requires another Go source file in a separate directory.

### Exercise 03: Exported and Unexported Identifiers

**Goal:** Understand Go visibility rules.

Tasks:
1. Create an exported function called `CalculateTotal()`.
2. Create an unexported function called `calculateDiscount()`.
3. Create an exported struct called `Product`.
4. Add an exported field called `Name`.
5. Add an unexported field called `price`.
6. Call both functions from the same package.

Remember: Both functions can be called inside their own package. The uppercase/lowercase visibility difference matters when accessing them from another package.

### Exercise 04: Module Commands

**Goal:** Understand Go module management.

Tasks:
1. Print the current Go version.
2. Display the current module information.
3. Learn what `go.mod` contains.
4. Learn what `go.sum` contains.
5. Run the following commands from the repository root:

```bash
go list -m
go list -m all
go list ./...
go mod verify
```

Do not create another `go.mod` file for this exercise.

### Exercise 05: Mini Bank Management Program

**Goal:** Apply packages, structs, methods, and functions in a small application.

Tasks:
1. Create a `Customer` struct.
2. Create an `Account` struct.
3. Implement deposit functionality.
4. Implement withdrawal functionality.
5. Display account details.
6. Prevent invalid withdrawals.
7. Display the final account balance.

Example output:

```text
Customer: Snegan
Initial Balance: 1000

Deposited: 500
Withdrawn: 200

Final Balance: 1300
```

This is a standalone single-file exercise. The package boundaries are discussed in the README; the seven-file limit means the exercises do not create additional package source files.

---

## 14. Run and Verify Day 30

Run these commands from the repository root:

```bash
cd ~/golang-90-days

gofmt -w day-30/

go run ./day-30

for i in {01..05}; do
    go run "./day-30/exercises/exercise-$i"
done

go test ./day-30/...

go vet ./day-30/...

go list ./day-30/...
```

## 15. Interview Questions

**1. What is a package in Go?**

A package is a collection of related Go source files that share a package name and provide related functionality.

**2. What is a Go module?**

A module is a collection of related packages managed together using a `go.mod` file.

**3. What is the purpose of `package main`?**

It declares an executable package. An executable package must contain a `main()` function.

**4. What is the difference between exported and unexported identifiers?**

Identifiers beginning with uppercase letters are exported. Identifiers beginning with lowercase letters are unexported.

**5. What is the purpose of `go.mod`?**

It defines the module path, Go version, and module requirements.

**6. What is the purpose of `go.sum`?**

It records cryptographic checksums used to verify module content.

**7. Can multiple Go files belong to the same package?**

Yes. Multiple files in the same directory can belong to the same package.

**8. What does `go mod tidy` do?**

It adds missing module requirements and removes requirements that are no longer needed.

**9. Can one module contain multiple packages?**

Yes. A module can contain multiple packages in different directories.

**10. Why do we create custom packages?**

To organize code, improve reusability, and separate responsibilities.

---

## Day 30 Summary

Today we learned:

- Package fundamentals.
- `package main` and `main()`.
- Multiple files in one package.
- Exported and unexported identifiers.
- Custom packages and imports.
- Modules and dependency management.
- `go.mod` and `go.sum`.
- Important Go module commands.
- Real-world backend project organization.

**Phase 2 is now complete!**

You have covered:

- Multiple return