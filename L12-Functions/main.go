package main

import "fmt"

func add(n1, n2 int) int {
	return n1 + n2
}

func square(num int) int {
	return num * num
}

func getInfo() (string, string, bool) {
	return "Maaz", "Manager", true
}

func processFx_1(fx func(num int) int) {
	result := fx(100)
	fmt.Println("result:", result)
}

func processFx_2(fx func(num int) int) int {
	return fx(4)
}

func processFx_3(fx func() int) int {
	return fx()
}

func main() {

	assign8 := func() int {
		return 8
	}

	value := assign8()
	fmt.Println(value) // 8
	fmt.Println()

	sum := add(value, 2)
	fmt.Println(sum) // 10
	fmt.Println()

	sum = add(sum, assign8())
	fmt.Println(sum) // 18
	fmt.Println()

	name, role, permission := getInfo()
	fmt.Println("name:", name)             // name: Maaz
	fmt.Println("role:", role)             // role: Manager
	fmt.Println("permission:", permission) // permission: true
	fmt.Println()

	processFx_1(func(num int) int { // assume func name: x10
		return num * 10
	}) // result: 1000
	fmt.Println()

	result := processFx_2(square)
	fmt.Println("result:", result) // result: 16
	fmt.Println()

	fmt.Println("result:", processFx_3(assign8)) // result: 8
	fmt.Println()
}
