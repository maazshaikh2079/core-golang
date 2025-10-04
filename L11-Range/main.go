package main

import (
	"fmt"
)

// iterating over data structures
func main() {
	// nums := []int{6, 7, 8}

	// for i, num := range nums {
	// 	fmt.Println(num, i)
	// }

	nums := []int{6, 7, 8}

	for idx, num := range nums {
		fmt.Printf("nums[%d] = %d\n", idx, num)
	}
	// nums[0] = 6
	// nums[1] = 7
	// nums[2] = 8
	fmt.Println()

	map1 := map[string]string{"fname": "jhon", "lname": "doe"}

	for key, value := range map1 {
		fmt.Printf("%s: %s\n", key, value)
	}
	// fname: jhon
	// lname: doe
	fmt.Println()

	for key := range map1 {
		fmt.Printf("%s\n", key)
	}
	// fname
	// lname
	fmt.Println()

	for _, value := range map1 {
		fmt.Printf("%s\n", value)
	}
	// jhon
	// doe
	fmt.Println()

	// idx = byte position in the string.
	// ucp = Unicode code point (rune).  rune: pronunciation -> roon
	for idx, ucp := range "maaz" {
		fmt.Println(idx, string(ucp))
	}
	// 0 m
	// 1 a
	// 2 a
	// 3 z

}
