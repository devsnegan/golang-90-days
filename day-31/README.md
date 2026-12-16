# Day 31: Memory Basics in Go

## Overview

Welcome to Day 31 of the 90 Days of Golang journey!

Today, we are starting Phase 3: **Go Memory Management**.

Every Go program uses memory to store variables, objects, and data while it runs.

Understanding how Go manages memory is important for building efficient backend applications, APIs, and microservices.

In this lesson, we will understand:

- What memory is.
- How variables are stored.
- What memory addresses are.
- How pointers work with memory.
- What stack and heap memory mean.
- How Go manages memory automatically.
- What garbage collection does.

---

## 1. What Is Memory?

Memory is the storage space used by a running program.

For example:

```go
package main

import "fmt"

func main() {
    age := 25
    name := "Snegan"

    fmt.Println(name)
    fmt.Println(age)
}
```

Here:

- `age` stores the integer value `25`.
- `name` stores the string value `"Snegan"`.
- Both variables require storage while the program executes.

Think of memory as a workspace where a program keeps the information it needs.

## 2. What Happens When We Declare a Variable?

Consider:

```go
package main

import "fmt"

func main() {
    number := 100

    fmt.Println(number)
}
```

When this program runs:

1. Go executes the `main()` function.
2. Storage is provided for `number`.
3. The value `100` is stored.
4. `fmt.Println()` reads and prints the value.
5. When the value is no longer needed, Go manages its lifetime and memory reclamation.

Important:

Go automatically manages memory. We do not manually allocate and free ordinary Go variables.

## 3. What Is a Memory Address?

A memory address identifies the location of a value in memory.

Go provides the `&` operator to get the address of a variable.

Example:

```go
package main

import "fmt"

func main() {
    age := 25

    fmt.Println("Value:", age)
    fmt.Println("Address:", &age)
}
```

Possible output:

```text
Value: 25
Address: 0xc0000120a0
```

Your address may be different.

Understand:

| Expression | Meaning |
|---|---|
| `age` | Value stored in the variable |
| `&age` | Address of the variable |

Remember:

- `&` gets an address.
- `*` dereferences a pointer to access its referenced value.

## 4. What Is a Pointer?

A pointer is a variable that stores the memory address of another variable.

Example:

```go
package main

import "fmt"

func main() {
    age := 25

    ptr := &age

    fmt.Println("Age:", age)
    fmt.Println("Pointer:", ptr)
    fmt.Println("Value through pointer:", *ptr)
}
```

Possible output:

```text
Age: 25
Pointer: 0xc0000120a0
Value through pointer: 25
```

Explanation:

- `ptr` stores the address of `age`.
- `*ptr` accesses the value at that address.
- Changing `*ptr` changes the original variable.

Example:

```go
*ptr = 30

fmt.Println(age) // 30
```

This is called dereferencing a pointer.

## 5. What Is Stack Memory?

The stack is used to manage function calls and their associated execution data.

Example:

```go
func calculate() {
    number := 100
    result := number * 2

    fmt.Println(result)
}
```

When `calculate()` executes, Go manages the function call and its associated stack information.

When the function returns, its stack frame is no longer active.

Important:

A local variable does not always have to be allocated on the stack. The compiler determines where its storage can safely live.

## 6. What Is Heap Memory?

The heap is an area used for values whose lifetime cannot safely be limited to an active function's stack frame.

Example:

```go
package main

import "fmt"

func createNumber() *int {
    number := 100

    return &number
}

func main() {
    ptr := createNumber()

    fmt.Println(*ptr)
}
```

Output:

```text
100
```

The function returns a pointer to `number`.

Even though `createNumber()` has returned, the pointer remains valid.

Go's compiler can determine that `number` must outlive the function and allocate it on the heap.

Important:

- Returning a pointer does not create a dangling pointer in Go.
- Not every local variable lives on the stack.
- Go uses escape analysis to help determine allocation decisions.

We