package main

import "fmt"

func main() {
	fmt.Println("Hello, World!")
	// fmt.Println(10.5)
	// var name  = "John"
	// fmt.Println(name)
	var isActive bool = true
	fmt.Println(isActive)
	var age int = 30
	fmt.Println(age)
	var pi float64 = 3.14
	fmt.Println(pi)

	name := "Alice"
	fmt.Println(name)


	i := 1
	for (i <= 5) {
		fmt.Println(i)
		i = i + 1 
		break
	}


	for i := range 11 {
		fmt.Println(i)
	}
}
