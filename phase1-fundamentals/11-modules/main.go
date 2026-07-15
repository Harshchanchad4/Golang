// Lesson 11: Modules
// ====================
// Modules are Go's dependency management system (since Go 1.11+).
//
// Key concepts:
// - go mod init → creates go.mod (defines your module)
// - go.mod → lists module name and dependencies
// - go.sum → checksums for dependency verification
// - go get → add/update dependencies
// - go mod tidy → clean up unused dependencies
// - Semantic versioning: v1.2.3
// - Module path = import path prefix
//
// This lesson focuses on understanding modules.
// Run the commands below in your terminal.

package main

import "fmt"

func main() {
	fmt.Println("=== Go Modules ===")
	fmt.Println()
	fmt.Println("Module commands to try:")
	fmt.Println()
	fmt.Println("1. Initialize a new module:")
	fmt.Println("   go mod init github.com/yourname/myproject")
	fmt.Println()
	fmt.Println("2. Check your go.mod:")
	fmt.Println("   cat go.mod")
	fmt.Println()
	fmt.Println("3. Add a dependency:")
	fmt.Println("   go get github.com/fatih/color")
	fmt.Println()
	fmt.Println("4. Clean up dependencies:")
	fmt.Println("   go mod tidy")
	fmt.Println()
	fmt.Println("5. See all dependencies:")
	fmt.Println("   go list -m all")
	fmt.Println()
	fmt.Println("6. Update a dependency:")
	fmt.Println("   go get -u github.com/fatih/color")
	fmt.Println()
	fmt.Println("7. Vendor dependencies (for offline builds):")
	fmt.Println("   go mod vendor")
}

// EXERCISES:
// 1. Create a new project folder and run: go mod init myproject
//    Look at the go.mod file
//
// 2. Add an external dependency:
//    go get github.com/fatih/color
//    Use it: color.Green("Hello!")
//
// 3. Run go mod tidy — what does it do?
//
// 4. Look at go.sum — what information does it contain?
//
// 5. Create a project with two local packages:
//    myproject/
//    ├── go.mod          (module myproject)
//    ├── main.go         (package main, imports "myproject/utils")
//    └── utils/
//        └── utils.go    (package utils)
