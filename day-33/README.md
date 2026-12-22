
# Day 33 - Escape Analysis in Go

## Topic

Understanding Escape Analysis in Go.

## 1. Introduction

Escape Analysis is a process performed by the Go compiler to determine where variables should be allocated.

The compiler decides whether a variable can remain on the stack or needs heap allocation.

Escape Analysis helps Go manage memory efficiently.

## 2. Why Escape Analysis?

Consider this example:

```go
func calculate() int {
    number := 100
    return number
}
```

Here:
- number is created inside calculate().
- It is used inside the function.
- Only its integer value is returned.
- The compiler can potentially keep it on the stack or optimize it.

## 3. Variable Escaping to Heap

Example:

```go
func createNumber() *int {
    number := 100
    return &number
}
```

Explanation:

1. number is created inside the function.
2. &number returns its address.
3. The pointer is returned to the caller.
4. The value must remain valid after the function returns.

The compiler may allocate number on the heap.

## 4. Pointer Does Not Always Mean Heap

Example:

```go
func calculate() int {
    number := 100
    pointer := &number

    return *pointer
}
```

Here:
- A pointer is created.
- The pointer is used only inside the function.
- The integer value is returned.

The compiler may keep the value on the stack or optimize it away.

Important: Using a pointer does not automatically mean heap allocation.

## 5. Global Pointer

Example:

```go
var globalPointer *int

func createNumber() {
    number := 500
    globalPointer = &number
}
```

The global variable stores the address of number.

The value needs to remain valid after createNumber() returns.

The compiler may allocate number on the heap.

## 6. Struct Escape Analysis

Example:

```go
type Employee struct {
    ID   int
    Name string
}

func createEmployee() *Employee {
    employee := Employee{
        ID:   101,
        Name: "Arun",
    }

    return &employee
}
```

The function returns a pointer to an Employee.

The compiler analyzes whether the struct needs heap allocation.

## 7. Escape Analysis Commands

Run basic escape analysis:

```bash
go build -gcflags="-m" ./day-33
```

Run detailed escape analysis:

```bash
go build -gcflags="-m=2" ./day-33
```

Inspect Exercise 02:

```bash
go build -gcflags="-m=2" ./day-33/exercises/exercise-02
```

Inspect Exercise 04:

```bash
go build -gcflags="-m=2" ./day-33/exercises/exercise-04
```

Important compiler messages:

- escapes to heap
- does not escape

The exact output depends on compiler optimizations and the Go version.

## 8. Exercises

### Exercise 01 - Local Variable Experiment
Understand local variables and function execution.

### Exercise 02 - Return Pointer from Function
Return a pointer to a local integer.

### Exercise 03 - Global Pointer Experiment
Store a pointer in a global variable.

### Exercise 04 - Struct Escape Analysis
Understand escape analysis using structs.

### Exercise 05 - Booking Management
Apply pointers and escape analysis to a booking example.

## 9. Interview Questions

1. What is Escape Analysis in Go?
2. Why does Go perform Escape Analysis?
3. What is the difference between stack and heap allocation?
4. Does returning a pointer always cause heap allocation?
5. What does "escapes to heap" mean?
6. What does "does not escape" mean?
7. How do you inspect Escape Analysis?
8. What is the purpose of -gcflags="-m"?
9. Can a pointer remain on the stack?
10. How does Escape Analysis help application performance?

## 10. Important Takeaways

- Escape Analysis is performed by the Go compiler.
- It helps determine where values should be allocated.
- Returning a pointer can cause a value to escape.
- Using a pointer does not automatically mean heap allocation.
- Global pointers can extend the lifetime of values.
- Compiler optimization affects allocation decisions.
- The garbage collector manages unreachable heap objects.

## 11. Run the Programs

Run the main program:

```bash
go run ./day-33
```

Run all five exercises:

```bash
for i in {01..05}; do
    echo "========== Exercise $i =========="
    go run "./day-33/exercises/exercise-$i"
done
```

Run tests:

```bash
go test ./day-33/...
```

Run static analysis:

```bash
go vet ./day-33/...
```

## 12. Next Day

Day 34 - Value vs Pointer Semantics in Go.

Learn how Go passes values to functions and how pointers allow functions to modify the original data.

---

LEARN • UNDERSTAND • EXPERIMENT • SHARE

dev_snegan
