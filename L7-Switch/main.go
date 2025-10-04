package main

import (
	"fmt"
	"time"
)

func main() {
	// simple switch
	i := 3
	switch i {
	case 1:
		println("one")
	case 2:
		println("two")
	case 3:
		println("three")
	default:
		println("other")
	}

	// multiple condition switch
	switch time.Now().Weekday() {
	case time.Saturday, time.Sunday:
		println("it's weekend")
	default:
		println("it's workday")
	}

	// type switch
	// whoAmI := func(i interface{}) {
	whoAmI := func(i any) { // <- mordern way
		fmt.Println("i:", i)
		switch i.(type) {
		case int:
			println("an integer")
		case string:
			println("a string")
		case bool:
			println("a boolean")
		default:
			println("other")
		}
	}

	whoAmI("golang")

}
