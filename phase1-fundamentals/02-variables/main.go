// Lesson 2: Variables & Types
// ============================
// Go is statically typed — every variable has a fixed type.
//
// Key concepts:
// - var name type = value  (explicit type)
// - name := value          (short declaration, type inferred)
// - Constants with const
// - Zero values: int=0, string="", bool=false
// - Basic types: int, float64, string, bool, byte, rune

package main

import "fmt"

func main() {
	// --- Declaration styles ---

	// Explicit type
	var age int = 25
	var name string = "Harsh"

	// Type inference with var
	var city = "Mumbai"

	// Short declaration (most common, only inside functions)
	language := "Go"
	year := 2026

	fmt.Println(name, age, city, language, year)

	// --- Zero values ---
	var defaultInt int
	var defaultString string
	var defaultBool bool
	var defaultFloat float64

	fmt.Printf("Zero values: int=%d, string=%q, bool=%t, float=%.1f\n",
		defaultInt, defaultString, defaultBool, defaultFloat)

	// --- Constants ---
	const pi = 3.14159
	const greeting = "Namaste"

	fmt.Println(greeting, "pi is", pi)

	// --- Multiple declarations ---
	var (
		firstName = "Harsh"
		lastName  = "Chanchad"
		isActive  = true
	)
	fmt.Printf("%s %s, active: %t\n", firstName, lastName, isActive)

	// --- Type conversions (Go doesn't auto-convert) ---
	intVal := 42
	floatVal := float64(intVal)
	fmt.Printf("int: %d, converted to float: %.1f\n", intVal, floatVal)
}

// EXERCISES:
// 1. Declare a variable using each of the 3 styles
// 2. Print the zero value of a []int (slice) — what is it?
// 3. Try assigning a string to an int variable — observe the error
// 4. Convert a float64 to int — what happens to the decimal part?
// 5. Create constants for your app name and version, print them
