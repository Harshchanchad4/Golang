// Lesson 4: Structs
// ==================
// Structs are Go's way of defining custom types — like classes but simpler.
// Go has no classes, no inheritance. Structs + methods = Go's OOP.
//
// Key concepts:
// - type Name struct { fields }
// - Methods with receivers
// - Struct embedding (composition over inheritance)
// - Exported vs unexported (Capital vs lowercase)
// - Struct tags (used by JSON, DB libraries)

package main

import (
	"encoding/json"
	"fmt"
)

// Define a struct
type Person struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
	City string `json:"city"`
}

// Method with a value receiver
func (p Person) Greet() string {
	return fmt.Sprintf("Hi, I'm %s, %d years old from %s", p.Name, p.Age, p.City)
}

// Method with a pointer receiver — can modify the struct
func (p *Person) HaveBirthday() {
	p.Age++
}

// Embedding — composition instead of inheritance
type Employee struct {
	Person         // embedded struct — Employee "inherits" Person's fields and methods
	Company string `json:"company"`
	Role    string `json:"role"`
}

func main() {
	// --- Creating structs ---

	// Named fields
	p1 := Person{Name: "Harsh", Age: 25, City: "Mumbai"}
	fmt.Println(p1.Greet())

	// Zero-value struct
	var p2 Person
	fmt.Printf("Zero person: %+v\n", p2)

	// Using new (returns a pointer)
	p3 := new(Person)
	p3.Name = "Alice"
	p3.Age = 30
	fmt.Println(p3.Greet())

	// --- Pointer receiver ---
	fmt.Printf("Before birthday: %d\n", p1.Age)
	p1.HaveBirthday()
	fmt.Printf("After birthday: %d\n", p1.Age)

	// --- Embedding ---
	emp := Employee{
		Person:  Person{Name: "Bob", Age: 28, City: "Delhi"},
		Company: "TechCorp",
		Role:    "Developer",
	}
	// Access embedded fields directly
	fmt.Println(emp.Name, "works at", emp.Company)
	// Call embedded methods directly
	fmt.Println(emp.Greet())

	// --- JSON serialization (struct tags in action) ---
	jsonData, _ := json.MarshalIndent(emp, "", "  ")
	fmt.Println("JSON:")
	fmt.Println(string(jsonData))

	// JSON deserialization
	jsonStr := `{"name": "Charlie", "age": 35, "city": "Pune"}`
	var p4 Person
	json.Unmarshal([]byte(jsonStr), &p4)
	fmt.Println("From JSON:", p4.Greet())
}

// EXERCISES:
// 1. Add an Email field to Person and update Greet()
// 2. Create a Rectangle struct with Width, Height and methods Area(), Perimeter()
// 3. Create a nested struct: Team has a Name and a slice of Persons
// 4. Try modifying a field with a value receiver vs pointer receiver — what happens?
// 5. Add a json tag `json:"-"` to a field and see what happens when you marshal
