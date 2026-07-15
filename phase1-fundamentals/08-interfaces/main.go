// Lesson 8: Interfaces
// ======================
// Interfaces define behavior. Any type that implements the methods satisfies
// the interface — no "implements" keyword needed (implicit/structural typing).
//
// Key concepts:
// - interface { Method() } defines a contract
// - Implicit satisfaction — just implement the methods
// - Empty interface (any / interface{}) holds any value
// - Type assertions and type switches
// - Interfaces enable polymorphism in Go
// - Small interfaces: io.Reader, io.Writer, fmt.Stringer, error

package main

import (
	"fmt"
	"math"
)

// --- Define an interface ---
type Shape interface {
	Area() float64
	Perimeter() float64
}

// --- Types that satisfy Shape ---

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

type Rectangle struct {
	Width, Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

// --- Using the interface ---
func printShapeInfo(s Shape) {
	fmt.Printf("  Type: %T, Area: %.2f, Perimeter: %.2f\n", s, s.Area(), s.Perimeter())
}

// --- fmt.Stringer interface (like toString) ---
func (c Circle) String() string {
	return fmt.Sprintf("Circle(r=%.1f)", c.Radius)
}

func (r Rectangle) String() string {
	return fmt.Sprintf("Rect(%.1f x %.1f)", r.Width, r.Height)
}

func main() {
	// Both Circle and Rectangle satisfy Shape
	c := Circle{Radius: 5}
	r := Rectangle{Width: 4, Height: 6}

	shapes := []Shape{c, r}
	fmt.Println("Shapes:")
	for _, s := range shapes {
		printShapeInfo(s)
	}

	// Stringer interface — fmt.Println uses it automatically
	fmt.Println("Stringer:", c) // prints "Circle(r=5.0)"
	fmt.Println("Stringer:", r) // prints "Rect(4.0 x 6.0)"

	// --- Empty interface (any) ---
	// any (or interface{}) can hold any value
	var anything any
	anything = 42
	fmt.Println("any holds int:", anything)
	anything = "hello"
	fmt.Println("any holds string:", anything)
	anything = Circle{Radius: 3}
	fmt.Println("any holds Circle:", anything)

	// --- Type assertion ---
	var s Shape = Circle{Radius: 10}

	// Assert that s is a Circle
	circle, ok := s.(Circle)
	if ok {
		fmt.Println("It's a circle with radius:", circle.Radius)
	}

	// --- Type switch ---
	describeShape(Circle{Radius: 7})
	describeShape(Rectangle{Width: 3, Height: 4})
}

func describeShape(s Shape) {
	switch v := s.(type) {
	case Circle:
		fmt.Printf("Circle with radius %.1f\n", v.Radius)
	case Rectangle:
		fmt.Printf("Rectangle %0.1f x %.1f\n", v.Width, v.Height)
	default:
		fmt.Println("Unknown shape")
	}
}

// EXERCISES:
// 1. Add a Triangle type that satisfies Shape
// 2. Create a Stringer interface method for a custom type
// 3. Write a function that takes []any and prints the type of each element
// 4. Create a small interface with 1 method — e.g., Speaker with Speak() string
//    Make Dog and Cat satisfy it
// 5. Why does Go prefer small interfaces (1-2 methods)?
//    Read: https://go.dev/doc/effective_go#interfaces
