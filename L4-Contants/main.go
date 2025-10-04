package main

import (
	"fmt"
	"log"
)

const age = 19

var salary float32 = 91035.33

// ctc := 1600000 // <- Error will be throw

func main() {

	const fname = "Maaz"
	const lname string = "Shaikh"
	// fname = "Muadh" // <- Error will be throw

	// const mname // <- Error will be throw (i.e. missing init expr for mname)
	// mname = "Arif"

	fmt.Println(age)
	fmt.Println(salary)

	const (
		port = 50000
		host = "localhost"
	)

	fmt.Println(host, ":", port)

	url := fmt.Sprintf("http://%s:%d/", host, port)
	fmt.Println(url)

	fmt.Printf("http://%s:%d/\n", host, port)

	log.Printf("http://%s:%d/\n", host, port)

}
