// Lesson 7: Maps
// ================
// Maps are Go's hash tables / dictionaries — key-value pairs.
//
// Key concepts:
// - map[KeyType]ValueType
// - make(map[K]V) to initialize
// - Lookup with comma-ok pattern
// - delete() to remove keys
// - Maps are reference types (like slices)
// - Iteration order is random
// - Zero value of a map is nil (must initialize before use)

package main

import "fmt"

func main() {
	// --- Creating maps ---

	// Literal
	ages := map[string]int{
		"Alice": 30,
		"Bob":   25,
		"Carol": 35,
	}
	fmt.Println("Ages:", ages)

	// make
	scores := make(map[string]int)
	scores["math"] = 95
	scores["science"] = 88
	fmt.Println("Scores:", scores)

	// --- Access ---
	fmt.Println("Alice's age:", ages["Alice"])

	// Key doesn't exist — returns zero value
	fmt.Println("Dave's age:", ages["Dave"]) // 0, not an error

	// Comma-ok pattern — the right way to check existence
	age, exists := ages["Dave"]
	if exists {
		fmt.Println("Dave is", age)
	} else {
		fmt.Println("Dave not found")
	}

	// --- Delete ---
	delete(ages, "Bob")
	fmt.Println("After delete:", ages)

	// --- Iteration (order is NOT guaranteed) ---
	fmt.Println("All ages:")
	for name, age := range ages {
		fmt.Printf("  %s: %d\n", name, age)
	}

	// --- Count words (common pattern) ---
	text := "go is great go is fast go is simple"
	wordCount := countWords(text)
	fmt.Println("Word counts:", wordCount)

	// --- Map of slices ---
	students := map[string][]string{
		"math":    {"Alice", "Bob"},
		"science": {"Carol", "Alice"},
	}
	students["math"] = append(students["math"], "Dave")
	fmt.Println("Math students:", students["math"])

	// --- Map of structs ---
	type Config struct {
		Host string
		Port int
	}
	servers := map[string]Config{
		"dev":  {Host: "localhost", Port: 8080},
		"prod": {Host: "api.example.com", Port: 443},
	}
	fmt.Printf("Dev server: %+v\n", servers["dev"])

	// --- Nil map trap ---
	var nilMap map[string]int
	fmt.Println("Read nil map:", nilMap["key"]) // 0, ok
	// nilMap["key"] = 1 // PANIC! can't write to nil map
	_ = nilMap
}

func countWords(s string) map[string]int {
	counts := make(map[string]int)
	// Simple split on spaces
	word := ""
	for _, ch := range s {
		if ch == ' ' {
			if word != "" {
				counts[word]++
				word = ""
			}
		} else {
			word += string(ch)
		}
	}
	if word != "" {
		counts[word]++
	}
	return counts
}

// EXERCISES:
// 1. Write a function that inverts a map (keys become values, values become keys)
// 2. Build a simple phone book: add, lookup, delete contacts
// 3. Group a slice of strings by their first letter using map[byte][]string
// 4. What happens if you use a slice as a map key? Why?
// 5. Write a function that merges two maps (second map wins on conflicts)
