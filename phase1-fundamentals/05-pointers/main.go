// Lesson 5: Pointers
// ====================
// Pointers hold the memory address of a value.
// Go uses pointers but has NO pointer arithmetic (unlike C).
//
// Key concepts:
// - &variable  → get the address (pointer to)
// - *pointer   → dereference (get the value at address)
// - *Type      → pointer type declaration
// - nil        → zero value of a pointer
// - Pointers let functions modify the original value

package main

import "fmt"

func main() {
	// --- Basics ---
	x := 42
	p := &x // p is a pointer to x

	fmt.Println("Value of x:", x)
	fmt.Println("Address of x:", p)
	fmt.Println("Value at p:", *p) // dereference

	// Modify through pointer
	*p = 100
	fmt.Println("x after *p = 100:", x) // x is now 100

	// --- Nil pointer ---
	var np *int
	fmt.Println("Nil pointer:", np) // <nil>
	// fmt.Println(*np) // PANIC! never dereference nil

	// --- Pointers with functions ---
	a := 10
	fmt.Println("Before increment:", a)
	increment(&a)
	fmt.Println("After increment:", a) // 11

	// Without pointer — value is copied, original unchanged
	b := 10
	incrementCopy(b)
	fmt.Println("After incrementCopy:", b) // still 10

	// --- Pointers with structs ---
	type User struct {
		Name  string
		Score int
	}

	u := User{Name: "Harsh", Score: 0}
	addScore(&u, 10)
	fmt.Printf("After addScore: %+v\n", u) // Score is 10

	// Go auto-dereferences struct pointers
	up := &u
	fmt.Println("Name via pointer:", up.Name) // no need for (*up).Name

	// --- new() returns a pointer ---
	n := new(int)  // allocates an int, returns *int
	fmt.Println("new(int):", *n) // 0 (zero value)
	*n = 55
	fmt.Println("After assignment:", *n)
}

// Pass by pointer — modifies original
func increment(val *int) {
	*val++
}

// Pass by value — works on a copy
func incrementCopy(val int) {
	val++ // this change is lost
}

// Pointer to struct
func addScore(u *User, points int) {
	u.Score += points
}

// EXERCISES:
// 1. Write a function swapInPlace(a, b *int) that swaps two integers using pointers
// 2. Create a struct and a method that takes *T receiver — mutate a field
// 3. What happens if you try to take the address of a constant? (&myConst)
// 4. Write a function that returns a pointer to a local variable — does it work? (yes, Go's escape analysis handles it)
// 5. Compare: pass a large struct by value vs by pointer. When would you choose each?
