// Lesson 6: Slices
// ==================
// Slices are Go's dynamic arrays — the most commonly used collection type.
//
// Key concepts:
// - Arrays are fixed-size, slices are dynamic
// - make([]T, len, cap) to create slices
// - append() to add elements
// - Slices are references to underlying arrays
// - Slice expressions: s[low:high]
// - len() vs cap()
// - range for iteration
// - copy() for independent copies

package main

import "fmt"

func main() {
	// --- Arrays (fixed size, rarely used directly) ---
	var arr [3]int = [3]int{1, 2, 3}
	fmt.Println("Array:", arr)

	// --- Slices ---

	// Literal
	fruits := []string{"apple", "banana", "cherry"}
	fmt.Println("Fruits:", fruits)

	// make(type, length, capacity)
	nums := make([]int, 3, 5)
	fmt.Printf("nums: %v, len=%d, cap=%d\n", nums, len(nums), cap(nums))

	// --- Append ---
	nums = append(nums, 10, 20)
	fmt.Printf("After append: %v, len=%d, cap=%d\n", nums, len(nums), cap(nums))

	// Append beyond capacity — Go allocates a new, larger array
	nums = append(nums, 30)
	fmt.Printf("Beyond cap: %v, len=%d, cap=%d\n", nums, len(nums), cap(nums))

	// --- Slicing ---
	s := []int{0, 1, 2, 3, 4, 5}
	fmt.Println("s[1:4]:", s[1:4]) // [1 2 3]
	fmt.Println("s[:3]:", s[:3])   // [0 1 2]
	fmt.Println("s[3:]:", s[3:])   // [3 4 5]

	// IMPORTANT: slices share underlying array
	a := s[1:4]
	a[0] = 99
	fmt.Println("After modifying slice a, original s:", s) // s[1] is now 99

	// --- Copy (independent) ---
	original := []int{1, 2, 3}
	clone := make([]int, len(original))
	copy(clone, original)
	clone[0] = 999
	fmt.Println("Original:", original) // unchanged
	fmt.Println("Clone:", clone)

	// --- Iteration with range ---
	colors := []string{"red", "green", "blue"}
	for i, color := range colors {
		fmt.Printf("  %d: %s\n", i, color)
	}
	// Skip index
	for _, color := range colors {
		fmt.Println("  Color:", color)
	}

	// --- Remove element (no built-in, use append trick) ---
	items := []string{"a", "b", "c", "d"}
	// Remove index 2 ("c")
	items = append(items[:2], items[3:]...)
	fmt.Println("After remove:", items) // [a b d]

	// --- Nil vs empty slice ---
	var nilSlice []int
	emptySlice := []int{}
	fmt.Println("nil slice:", nilSlice == nil)   // true
	fmt.Println("empty slice:", emptySlice == nil) // false
	// Both have len 0 and work with append
}

// EXERCISES:
// 1. Write a function that filters even numbers from a slice
// 2. Write a function that reverses a slice in place
// 3. Implement a simple stack (push/pop) using a slice
// 4. What happens if you append to a slice that was created from slicing another?
// 5. Create a 2D slice (slice of slices) — e.g., a 3x3 grid
