// struct embedding

package main

import (
	"fmt"
	"time"
)

type customer struct {
	name  string
	phone string
}

type order struct {
	id     string
	amount float32
	status string
	customer
	createdAt time.Time // nanosecond precision
}

func main() {

	newCustomer := customer{
		name:  "john",
		phone: "123456890",
	}

	newOrder := order{
		id:        "1",
		amount:    30,
		status:    "delivered",
		customer:  newCustomer,
		createdAt: time.Now().Local(),
	}

	fmt.Println("newOrder:", newOrder)
	// newOrder: {1 30 delivered {john 123456890} {345305600 63894857968 0x7ff6c4690f80}}
	fmt.Println("newCustomer:", newCustomer) // newCustomer: {john 123456890}
	fmt.Println()

	newOrder2 := order{
		id:     "2",
		amount: 60,
		status: "cancled",
		customer: customer{
			name:  "shawn",
			phone: "123456890",
		},
		createdAt: time.Now().Local(),
	}

	fmt.Println("newOrder2:", newOrder2)
	// newOrder2: {2 60 cancled {shawn 123456890} {745368500 63894858139 0x7ff683e20f80}
	fmt.Println("newCustomer:", newCustomer) // newCustomer: {john 123456890}
	fmt.Println()

	newOrder.customer.name = "ron"

	fmt.Println("newOrder:", newOrder)
	// newOrder: {1 30 delivered {ron 123456890} {345305600 63894857968 0x7ff6c4690f80}}
	fmt.Println("newCustomer:", newCustomer) // newCustomer: {ron 123456890}
	fmt.Println()

}
