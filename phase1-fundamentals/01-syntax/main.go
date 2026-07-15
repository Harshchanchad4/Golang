// Lesson 1: Go Syntax Basics
// ===========================
// Go is a statically typed, compiled language.
// Every Go program starts with a package declaration and a main function.
//
// Key concepts:
// - package main: defines an executable program
// - import: brings in other packages
// - func main(): entry point of the program
// - fmt.Println: prints to stdout
// - // for single-line comments, /* */ for multi-line
// - Semicolons are auto-inserted (don't write them)
// - Opening brace { must be on the same line as the statement

package main

import "fmt"

func main() {
	// Basic printing
	fmt.Println("Hello, Go Harsh!")
	fmt.Println("Go is compiled, not interpreted.")

	// Print with formatting
	fmt.Printf("Go was created at %s in %d\n", "Google", 2009)

	// Multiple values
	fmt.Println("One", "Two", "Three")
}

// EXERCISES:
// 1. Change the message to print your name
// 2. Use fmt.Printf to print: "I am learning Go in 2026"
// 3. Try putting the opening brace { on the next line — see what error you get
// 4. Try importing a package you don't use — see what happens
