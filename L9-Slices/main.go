package main

import (
	"fmt"
	"slices"
)

// slice -> dynamic array
// most used construct in go
// + useful methods

func main() {
	// uninitialized slice is nil
	var slice []int
	fmt.Println(slice == nil) // true
	fmt.Println(len(slice))   // 0
	println()

	var slice2 = make([]int, 0, 5)
	// capacity -> maximum numbers of elements can fit
	fmt.Println(cap(slice2))   // 5
	fmt.Println(len(slice2))   // 0
	fmt.Println(slice2 == nil) // false
	println()

	slice3 := []int{}

	slice3 = append(slice3, 20)
	slice3 = append(slice3, 10)

	fmt.Println(slice3) // [20 10]
	fmt.Println()

	slice3[0] = 30
	slice3[1] = 50
	// slice3[2] = 40 // <- Error: panic: runtime error: index out of range [2] with length 2
	fmt.Println(slice3)      // [30 50]
	fmt.Println(cap(slice3)) // 2
	fmt.Println(len(slice3)) // 2
	fmt.Println()

	var slice4 = make([]int, 0, 5)
	slice4 = append(slice4, 2)
	slice4 = append(slice4, 3)
	fmt.Println(slice4) // [2 3]

	var slice5 = make([]int, len(slice4))
	fmt.Println(slice5) // [0 0]

	var slice6 = make([]int, cap(slice4))
	fmt.Println(slice6) // [0 0 0 0 0]

	fmt.Println()

	// copy function
	copy(slice4, slice3)
	fmt.Println(slice3) // [30 50]
	fmt.Println(slice4) // [30 50]
	fmt.Println()

	// slice operator
	var slice7 = []int{5, 2, 4, 3, 1}
	fmt.Println(slice7)      // [5 2 4 3 1]
	fmt.Println(slice7[0:1]) // [5]
	fmt.Println(slice7[:2])  // [5 2]
	fmt.Println(slice7[1:])  // [2 4 3 1]
	fmt.Println(slice7[:])   // [5 2 4 3 1]
	fmt.Println()

	// slices
	var slice8 = []int{1, 2, 3}
	var slice9 = []int{1, 2, 4}
	fmt.Println(slices.Equal(slice8, slice9)) // false
	fmt.Println()

	var slice2d = [][]int{{4, 5, 6}, {1, 2, 3}}
	fmt.Println(slice2d) // [[4 5 6] [1 2 3]]

}
