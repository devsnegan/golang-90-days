# Day 29 – Panic and Recover in Go

## Overview

Welcome to Day 29 of the 90 Days of Golang Challenge.

Today, we will learn how Go handles unexpected runtime situations using `panic` and `recover`.

In Go, functions generally communicate failures by returning errors. However, sometimes an unexpected situation occurs that prevents normal execution.

Go provides two built-in mechanisms:

- `panic()` – stops normal execution and begins unwinding the current goroutine's call stack.
- `recover()` – catches a panic and allows the program to regain control.

We will also understand how `defer` works during panic unwinding and how recovery middleware protects HTTP servers.

---

# 1. Learning Objectives

By the end of Day 29, you should understand:

1. What panic is in Go.
2. Why and when panic occurs.
3. How the `panic()` function works.
4. What happens when a panic occurs inside a function.
5. How Go unwinds the call stack.
6. How `defer` behaves during panic.
7. What `recover()` does.
8. Why recover must be called from a deferred function.
9. Difference between `panic` and `error`.
10. How to implement HTTP recovery middleware.
11. How to handle unexpected failures in backend applications.

---

# 2. What Is Panic in Go?

A panic is a runtime condition that stops normal execution of the current goroutine.

Go provides the built-in `panic()` function.

Syntax:

```go
panic(value)
```

The value can be of any type.

Example:

```go
package main

import "fmt"

func main() {
    fmt.Println("Application started")

    panic("Something went wrong!")

    fmt.Println("Application completed")
}
```

Output:

```text
Application started
panic: Something went wrong!
```

The final print statement never executes.

## Why?

When Go encounters `panic()`:

1. Normal execution of the current function stops.
2. Go starts unwinding the function call stack.
3. Deferred functions are executed.
4. If the panic is not recovered, the program terminates.

Important: Panic affects the current goroutine. An unrecovered panic terminates the entire Go program.

---

# 3. Understanding Panic Through Function Calls

Consider three functions:

```go
package main

import "fmt"

func first() {
    fmt.Println("First function started")

    second()

    fmt.Println("First function completed")
}

func second() {
    fmt.Println("Second function started")

    panic("Something failed")

    fmt.Println("Second function completed")
}

func main() {
    first()

    fmt.Println("Main completed")
}
```

Output:

```text
First function started
Second function started
panic: Something failed
```

## What happens internally?

The execution flow is:

```text
main()
   |
   v
first()
   |
   v
second()
   |
   v
panic()
```

When `second()` calls panic:

- `second()` stops normal execution.
- Go begins unwinding the call stack.
- Deferred functions execute during unwinding.
- The panic moves through the calling functions.
- Without recovery, the program terminates.

Neither `first()` nor `main()` resumes at the statement following the panicking call.

---

# 4. What Is Defer?

Before understanding recover, we need to understand `defer`.

The `defer` keyword schedules a function call to execute when the surrounding function returns.

Example:

