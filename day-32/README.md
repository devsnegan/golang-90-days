
# Day 32 - Stack vs Heap in Go

## Topic

Understanding Stack and Heap Memory in Go.

## 1. Introduction

When a Go program runs, it needs memory to store variables, function calls, objects, and other data.

Two important memory concepts are:

1. Stack
2. Heap

Understanding these concepts helps us understand how Go manages memory and how the garbage collector works.

## 2. What is Stack Memory?

The stack is used to manage function calls and their execution data.

Whenever a function is called, its execution needs a stack frame.

A stack frame can contain:
- Function parameters
- Local variables
- Return information
- Other execution-related data

Example:

```go
func calculate() {
    number := 100
    fmt.Println(number)
}
```

When calculate() executes, Go manages the function's execution using its goroutine stack.

When the function returns, its stack frame is no longer needed.

Important:
- Each goroutine has its own stack.
- Goroutine stacks can grow and shrink.
- A local variable is not guaranteed to be stored on the stack. The compiler decides where it belongs.

## 3. What is Heap Memory?

The heap is memory used for values that need to remain available beyond a particular function's execution or otherwise cannot be kept on the stack.

Example:

```go
func createNumber() *int {
    number := 100
    return &number
}
```

The function returns the address of number.

The returned value must remain valid after createNumber() returns.

Go's compiler uses escape analysis to decide whether the variable needs heap allocation.

Important:
- Heap objects are managed by Go's garbage collector.
- Not every variable is allocated on the heap.
- Returning a pointer does not automatically guarantee heap allocation in every situation.

## 4. Stack vs Heap

| Stack | Heap |
|---|---|
| Manages function call frames | Stores dynamically managed values |
| Each goroutine has its own stack | Heap is shared by the Go program |
| Stack frames are released as calls return | Unreachable objects can be collected |
| Stack grows and shrinks | Heap is managed by the runtime |
| Managed as part of function execution | Managed with garbage collection |

## 5. Function Call Order

Consider:

```go
func first() {
    second()
}

func second() {
    third()
}

func third() {
    fmt.Println("Inside third")
}
```

Execution order:

1. main calls first().
2. first calls second().
3. second calls third().
4. third completes.
5. second completes.
6. first completes.
7. main continues.

This follows the Last In, First Out (LIFO) principle.

## 6. Returning a Pointer

Example:

```go
func createNumber() *int {
    number := 50
    return &number
}
```

Explanation:

- `number` stores an integer.
- `&number` gets its memory address.
- `*int` represents a pointer to an integer.
- The returned pointer can be used after the function returns.

Go guarantees that the returned value remains valid. The compiler decides whether it needs heap allocation.

## 7. Escape Analysis

Escape analysis is a compiler process that determines whether values can remain on the stack or need to escape to the heap.

Run:

```bash
go build -gcflags="-m=2" ./day-32
```

For Exercise 04:

```bash
go build -gcflags="-m=2" ./day-32/exercises/exercise-04
```

Look for messages such as:

```text
escapes to heap
```

The exact compiler output depends on the code and compiler optimizations.

## 8. Practical Example - Booking Management

In Exercise 05, we create a Booking struct and return its pointer.

We then update the booking status through that pointer.

This demonstrates how pointers allow functions to work with the same underlying value.

## 9. Exercises

### Exercise 01 - Function Call Stack
Understand nested function calls and their execution order.

### Exercise 02 - Local Variables
Observe local variables across multiple function calls.

### Exercise 03 - Returning a Pointer
Create a function that returns a pointer to an integer.

### Exercise 04 - Heap Allocation Experiment
Inspect compiler escape analysis.

### Exercise 05 - Booking Management
Create and update a booking using a struct pointer.

## 10. Interview Questions

1. What is stack memory?
2. What is heap memory?
3. What is the difference between stack and heap?
4. What is a stack frame?
5. Does every function call create a stack frame?
6. What is escape analysis?
7. Can a function return a pointer to a local variable in Go?
8. Does returning a pointer always mean heap allocation?
9. What is the relationship between heap memory and garbage collection?
10. Does every goroutine have its own stack?

## 11. Important Takeaways

- Stack manages function execution.
- Each goroutine has its own stack.
- Heap stores values that require heap allocation.
- Go automatically manages memory.
- Escape analysis helps the compiler decide where values should live.
- The garbage collector reclaims unreachable heap objects.

## 12. Commands

Run the main program:

```bash
go run ./day-32
```

Run all exercises:

```bash
for i in {01..05}; do
    echo "Running Exercise $i"
    go run "./day-32/exercises/exercise-$i"
done
```

Run tests:

```bash
go test ./day-32/...
```

Run static analysis:

```bash
go vet ./day-32/...
```

## 13. Next Day

Day 33 - Escape Analysis in Go

Learn how the Go compiler decides whether variables can remain on the stack or need to move to the heap.

---

**LEARN • UNDERSTAND • EXPERIMENT • SHARE**

dev_snegan
