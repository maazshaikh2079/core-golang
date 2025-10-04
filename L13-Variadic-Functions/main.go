package main

import "fmt"

func add(nums ...int) int {
	total := 0

	for _, num := range nums {
		total = total + num
	}

	return total
}

func main() {

	nums := []int{5, 3, 2, 1, 4}

	sum := add(nums...)

	fmt.Println(sum)

}
