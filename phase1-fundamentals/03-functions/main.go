// Lesson 3: Functions
// ====================
// Functions are first-class citizens in Go.
//
// Key concepts:
// - func name(params) returnType { }
// - Multiple return values
// - Named return values
// - Variadic functions (...)
// - Functions as values (first-class)
// - defer keyword

package main

import "fmt"

// Basic function
func greet(name string) string {
	return "Hello, " + name + "!"
}

// Multiple parameters of same type
func add(a, b int) int {
	return a + b
}

// Multiple return values — very common in Go
func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("cannot divide by zero")
	}
	return a / b, nil
}

// Named return values
func swap(a, b string) (first, second string) {
	first = b
	second = a
	return // "naked return" — returns named values
}

// Variadic function — accepts any number of args
func sum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

func main() {
	// Basic call
	fmt.Println(greet("Harsh"))

	// Multiple returns
	result, err := divide(10, 3)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Printf("10 / 3 = %.2f\n", result)
	}

	// Ignoring a return value with _
	_, err2 := divide(5, 0)
	fmt.Println("Divide by zero:", err2)

	// Named returns
	a, b := swap("first", "second")
	fmt.Println("Swapped:", a, b)

	// Variadic
	fmt.Println("Sum:", sum(1, 2, 3, 4, 5))

	// Functions as values
	double := func(n int) int {
		return n * 2
	}
	fmt.Println("Double 5:", double(5))

	// Defer — runs when the surrounding function returns
	// Deferred calls execute in LIFO order
	defer fmt.Println("This prints last (defer 1)")
	defer fmt.Println("This prints second-to-last (defer 2)")

	fmt.Println("This prints first")
}

// EXERCISES:
// 1. Write a function that returns the min and max of two integers
// 2. Write a multiply function that takes variadic ints and returns the product
// 3. Write a function that takes a func(int) int and an int, applies the function
// 4. Use defer to print "START" and "END" around some work
// 5. What happens if you call divide(10, 0) without checking the error?
