package main

import "fmt"

func main() {
	var arr [4]int
	arr[0] = 11

	fmt.Println(arr)      // [11 0 0 0]
	fmt.Println(len(arr)) // 4

	var states [4]bool
	states[1] = true
	fmt.Println(states)      // [false true false false]
	fmt.Println(len(states)) // 4

	var names [6]string
	names[len(names)-1] = "Maaz" // names[5] = "Maaz"
	fmt.Println(names)           // [     Maaz]

	// To declare it in single line
	nums := [3]int{3, 2, 1}
	fmt.Println(nums) // [3 2 1]

	// 2d arrays
	nums2d := [2][2]int{{3, 2}, {4, 5}}
	fmt.Println(nums2d) // [[3 2] [4 5]]

	// - fixed size, that is predictable
	// - Memory optimazation
	// - Contant time access
}
