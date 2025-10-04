package main

import "fmt"

func main() {
	// var name string = "Maaz"
	// var age int = 19
	// fmt.Println(name)
	// fmt.Println(age)

	// infer
	// var name = "Maaz"
	// fmt.Println(name)

	// shorthand syntax
	// name := "Maaz"
	// fmt.Println(name)

	// type safety
	var name string
	name = "Maaz Arif Shaikh"
	// name = 100 // <- this will throw an Error
	fmt.Println(name)

	// var salary float32 = 1256334.61
	var salary float32
	salary = 1256334.61
	salary = 20
	// salary = "1256334.61 INR" // <- this will throw an Error
	// salary := 30 // <- this will throw "redeclaration" error (Error: no new variables on left side of :=)
	fmt.Println(salary)
}
