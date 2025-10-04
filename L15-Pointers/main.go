package main

import "fmt"

func changeNumByVal(num int) {
	num = 5
	fmt.Printf("changeNumByVal -> num: %d\n", num)
}

func changeNumByRef(num *int) {
	*num = 5
	fmt.Printf("changeNumByRef -> *num: %d\n", *num)
}

func main() {
	num := 1

	fmt.Println("main -> num:", num)
	fmt.Println()

	changeNumByVal(num)
	fmt.Println("main -> num:", num)
	fmt.Println()

	changeNumByRef(&num)
	fmt.Println("main -> num:", num)

}

// op:-
// main -> num: 1

// changeNumByVal -> num: 5
// main -> num: 1

// changeNumByRef -> *num: 5
// main -> num: 5
