
# Day 27 - Custom Errors in Go

## Topics Covered

- What are custom errors?
- Go error interface
- Creating custom error types
- Implementing Error() string
- Returning custom errors from functions
- Accessing custom error fields
- Type assertions with custom errors
- errors.As()
- Wrapping errors using fmt.Errorf() and %w

## Main Example

Created an AppError struct with Code and Message fields.

Implemented Error() string to satisfy Go's built-in error interface.

## Exercises

1. Age Error
2. Bank Custom Error
3. User Not Found Error
4. Access Custom Error Fields
5. Wrapped Custom Errors

## Key Learning

A custom error type implements the error interface
by providing an Error() string method.

errors.As() helps retrieve a particular error type
even when the error has been wrapped.
