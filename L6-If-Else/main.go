package main

import "fmt"

func main() {

	// age := 6
	// if age >= 18 {
	// 	fmt.Println("person is an adult")
	// } else {
	// 	fmt.Println("person is not an adult")
	// }

	// age := 16
	// if age >= 18 {
	// 	fmt.Println("person is an adult")
	// } else if age >= 12 {
	// 	fmt.Println("person is a teenager")
	// } else {
	// 	fmt.Println("person is not an adult")
	// }

	role := "manager"
	hasPermission := false

	if role == "manager" && hasPermission {
		fmt.Println("Access granted!")
	} else {
		fmt.Println("Access denied!")
	}

	// declare a variable inside if construct
	if age := 16; age >= 18 {
		fmt.Println("person is an adult")
	} else if age >= 12 {
		fmt.Println("person is a teenager")
	} else {
		fmt.Println("person is not an adult")
	}

	// go does not have ternary, you will have to use normal if else

}
