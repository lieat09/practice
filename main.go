package main

import "fmt"

func square(x int) {
	fmt.Printf("Square of %d: %d\n", x, x*x)
}

func introduce(name string, age int) {
	fmt.Printf("My name is %s and I am %d years old.", name, age)
}

func isAdult(age int) bool {
	return age >= 18
}

func main() {
	var name string = "陳品傑"
	var age int = 25
	var isStudent bool = false
	var squareArg int = 10

	fmt.Println("Hello, world!")
	fmt.Printf("Name: %s, Age: %d, Is Student: %t\n", name, age, isStudent)
	square(squareArg)
	introduce(name, age)
	fmt.Printf("Is %s an adult? %t\n", name, isAdult(age))
}
