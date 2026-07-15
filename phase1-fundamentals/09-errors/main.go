// Lesson 9: Error Handling
// =========================
// Go handles errors explicitly — no exceptions, no try/catch.
// Errors are values returned from functions.
//
// Key concepts:
// - error is a built-in interface: Error() string
// - Return errors as the last return value
// - Always check errors (if err != nil)
// - fmt.Errorf for formatted errors
// - errors.New for simple errors
// - Custom error types
// - errors.Is and errors.As for comparison
// - Wrapping errors with %w

package main

import (
	"errors"
	"fmt"
	"strconv"
)

// --- Custom error types ---

// Sentinel errors — predefined, comparable errors
var (
	ErrNotFound   = errors.New("not found")
	ErrOutOfRange = errors.New("out of range")
)

// Custom error type with extra context
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error: %s — %s", e.Field, e.Message)
}

// --- Functions that return errors ---

func findUser(id int) (string, error) {
	users := map[int]string{1: "Alice", 2: "Bob"}

	name, exists := users[id]
	if !exists {
		return "", fmt.Errorf("findUser(%d): %w", id, ErrNotFound)
	}
	return name, nil
}

func validateAge(age int) error {
	if age < 0 || age > 150 {
		return &ValidationError{
			Field:   "age",
			Message: fmt.Sprintf("%d is not a valid age", age),
		}
	}
	return nil
}

func main() {
	// --- Basic error handling ---
	name, err := findUser(1)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Found:", name)
	}

	// Error case
	_, err = findUser(99)
	if err != nil {
		fmt.Println("Error:", err)
	}

	// --- errors.Is (check against sentinel errors, works with wrapping) ---
	_, err = findUser(99)
	if errors.Is(err, ErrNotFound) {
		fmt.Println("User was not found (checked with errors.Is)")
	}

	// --- errors.As (extract a specific error type) ---
	err = validateAge(-5)
	var valErr *ValidationError
	if errors.As(err, &valErr) {
		fmt.Printf("Validation failed — field: %s, message: %s\n", valErr.Field, valErr.Message)
	}

	// --- Wrapping errors for context ---
	err = processInput("not-a-number")
	if err != nil {
		fmt.Println("Process error:", err)
		// Unwrap chain: processInput → parseAge → strconv
	}

	// --- Multiple returns pattern ---
	results := []string{"42", "abc", "17", "-5"}
	for _, input := range results {
		if age, err := parseAge(input); err != nil {
			fmt.Printf("  %q → error: %v\n", input, err)
		} else {
			fmt.Printf("  %q → age: %d\n", input, age)
		}
	}
}

func parseAge(s string) (int, error) {
	age, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("parseAge(%q): %w", s, err)
	}
	if err := validateAge(age); err != nil {
		return 0, fmt.Errorf("parseAge(%q): %w", s, err)
	}
	return age, nil
}

func processInput(input string) error {
	_, err := parseAge(input)
	if err != nil {
		return fmt.Errorf("processInput: %w", err)
	}
	return nil
}

// EXERCISES:
// 1. Write a divide(a, b float64) (float64, error) function
// 2. Create a custom error type for "insufficient funds" with Amount and Balance
// 3. Write a chain of 3 functions that wrap errors at each level — print the full chain
// 4. Use errors.Is and errors.As in a real scenario
// 5. What's the difference between errors.New() and fmt.Errorf()?
//    When do you use %w vs %v in fmt.Errorf?
