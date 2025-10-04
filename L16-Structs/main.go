package main

import (
	"fmt"
	"time"
)

type order struct {
	id        string
	amount    float32
	status    string
	createdAt time.Time // nanosecond precision
}

func newOrder(id string, amount float32, status string) *order {
	// initial setup (constructor)
	myOrder := order{
		id:        id,
		amount:    amount,
		status:    status,
		createdAt: time.Now().Local(),
	}

	return &myOrder
}

// receiver type
func (o *order) setStatus(status string) {
	o.status = status
}

func (o order) getAmount() float32 {
	return o.amount
}

func main() {
	myOrder := order{
		id:     "1",
		amount: 50.00,
		status: "delivered",
		// createdAt: time.Now().Local(), // note: uncommenting this will work
	}

	myOrder.createdAt = time.Now().Local()

	fmt.Println("myOrder =", myOrder)
	// myOrder = {1 50 delivered {13992428941900201528 505101 0x7ff66231ff80}}
	fmt.Println()

	fmt.Println("Order details:-")
	fmt.Println("id:", myOrder.id)
	fmt.Println("amount:", myOrder.amount)
	fmt.Println("status:", myOrder.status)
	fmt.Println("order placed at:", myOrder.createdAt)
	// Order details:-
	// id: 1
	// amount: 50
	// status: delivered
	// order placed at: 2025-09-30 20:19:10.830715 +0530 IST
	fmt.Println()

	myOrder2 := order{
		id:        "2",
		amount:    100,
		status:    "delivered",
		createdAt: time.Now().Local(),
	}

	fmt.Println("myOrder2 =", myOrder2)
	//  myOrder2 = {2 100 delivered {446569600 63894840415 0x7ff78d690f80}}
	fmt.Println()

	myOrder2.setStatus("cancled")

	fmt.Println("myOrder2 =", myOrder2)
	//  myOrder2 = {2 100 cancled {241272000 63894843172 0x7ff6f2050f80}}
	fmt.Println()

	fmt.Println("myOrder2.amount:", myOrder2.getAmount())
	// myOrder2.amount: 100
	fmt.Println()

	// if you don't set any field, default value is zero value
	// int => 0, float => 0, string "", bool => false
	myOrder3 := order{
		id: "3",
	}

	fmt.Println("myOrder3 =", myOrder3) // myOrder3 = {3 0  {0 0 <nil>}}
	fmt.Println()

	myOrder4 := *newOrder("4", 200.00, "cancled")

	fmt.Println("myOrder4 =", myOrder4)
	// myOrder4 = {4 200 cancled {339939200 63894846081 0x7ff61ace0f80}}
	fmt.Println()

	fmt.Println("myOrder4.amount =", myOrder4.getAmount()) // myOrder4.amount = 200
	fmt.Println()

	myOrder4.setStatus("delivered")

	fmt.Println("myOrder4.status =", myOrder4.status) // myOrder4.status = delivered
	fmt.Println()

	language := struct {
		name   string
		isGood bool
	}{"golang", true}

	fmt.Println("langauge =", language) // langauge = {golang true}
	fmt.Println()

	if language.isGood {
		fmt.Printf("%s is good", language.name)
	} else {
		fmt.Printf("%s is not good", language.name)
	}
	// golang is good

}
