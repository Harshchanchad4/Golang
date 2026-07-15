// Lesson 10: Packages
// =====================
// Packages organize Go code into reusable units.
//
// Key concepts:
// - Every file belongs to a package
// - package main → executable, others → libraries
// - Exported = Capitalized, unexported = lowercase
// - Import paths map to directories
// - One package per directory
// - init() functions run automatically on import
//
// This lesson has multiple files to show package structure.
// See the mathutil/ and stringutil/ subdirectories.

package main

import (
	"fmt"
)

// In a real project you'd import your own packages like:
//   import "yourmodule/mathutil"
//   import "yourmodule/stringutil"
//
// For now, we'll demonstrate the concepts inline and you can
// try creating the actual packages as an exercise.

func main() {
	fmt.Println("=== Package Concepts ===")
	fmt.Println()

	// Exported vs Unexported
	fmt.Println("In Go, visibility is controlled by capitalization:")
	fmt.Println("  - Add() → exported (public), usable from other packages")
	fmt.Println("  - add() → unexported (private), only within same package")
	fmt.Println()

	// Standard library packages you'll use often
	fmt.Println("Key standard library packages:")
	fmt.Println("  fmt     → formatting and printing")
	fmt.Println("  os      → operating system functions, env vars, files")
	fmt.Println("  io      → basic I/O interfaces")
	fmt.Println("  strings → string manipulation")
	fmt.Println("  strconv → string ↔ number conversion")
	fmt.Println("  errors  → error creation and inspection")
	fmt.Println("  log     → logging")
	fmt.Println("  net/http → HTTP client and server")
	fmt.Println("  encoding/json → JSON encode/decode")
	fmt.Println("  time    → time and duration")
	fmt.Println("  path/filepath → file path manipulation")
}

// EXERCISES:
// 1. Create a directory mathutil/ with a file mathutil.go:
//      package mathutil
//      func Add(a, b int) int { return a + b }
//    Import and use it from main.go
//
// 2. Add an unexported helper in mathutil. Try calling it from main — what happens?
//
// 3. Add an init() function to mathutil that prints "mathutil loaded"
//    When does it run?
//
// 4. Create stringutil/ with Reverse(s string) string
//
// 5. Explore a standard library package:
//    Run: go doc strings
//    Run: go doc strings.Contains
