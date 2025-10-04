package main

import (
	"fmt"
	"maps"
)

// maps -> hash, object, dict
func main() {

	// create map
	map1 := make(map[string]string)
	map1["name"] = "Maaz"
	map1["place"] = "Mumbai"
	fmt.Println(map1)                        // map[name:Maaz place:Mumbai]
	fmt.Println(map1["name"], map1["place"]) // Maaz Mumbai
	fmt.Println(map1["country"])             // ""
	// IMP: if key does not exists in the map then it returns zero / "" value
	fmt.Println()

	map2 := make(map[string]int)
	map2["age"] = 19
	map2["salary"] = 300000
	fmt.Println(map2)                        // map[age:19 salary:300000]
	fmt.Println(map2["age"], map2["salary"]) // 19 300000
	fmt.Println(map2["phone"])               // 0
	fmt.Println(len(map2))                   // 2
	fmt.Println()

	delete(map2, "salary")
	fmt.Println(map2) // map[age:19]
	fmt.Println()

	clear(map2)
	fmt.Println(map2) // map[]
	fmt.Println()

	map3 := map[string]int{"phones": 3, "price": 30000}
	fmt.Println(map3) // map[phones:3 price:30000]
	fmt.Println()

	value, ok := map3["phones"]
	// fmt.Println(value) // 3
	if ok {
		fmt.Println("status: ok")    // status: ok
		fmt.Println("value:", value) // value: 3
	} else {
		fmt.Println("status: not ok")
		fmt.Println("Message: Could not find value of the respective key")
	}
	fmt.Println()

	map4 := map[string]int{"price": 40000, "phones": 3}
	map5 := map[string]int{"price": 80000, "phones": 8}
	fmt.Println(maps.Equal(map4, map5)) // false
	fmt.Println()

}
