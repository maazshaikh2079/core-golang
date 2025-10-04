package main

import "fmt"

func printFx[T int | bool, S string](items []T, name S) {
	for _, item := range items {
		fmt.Print(item)
	}
	fmt.Println("\nname:", name)
}

// LIFO
// type stack[T any] struct {
type stack[T comparable] struct {
	elements []T
}

func main() {

	nums := []int{1, 2, 3}
	printFx(nums, "numbers")
	// 123
	// name: numbers
	fmt.Println()

	vals := []bool{true, false, true}
	printFx(vals, "boolean values")
	// truefalsetrue
	// name: boolean values
	fmt.Println()

	myStack := stack[string]{
		elements: []string{"one", "two", "six"},
	}
	fmt.Println(myStack)
	// {[one two six]}
	fmt.Println()

}
