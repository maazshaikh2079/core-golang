package main

import "fmt"

// type OrderStatus int

// const (
// 	Received  OrderStatus = iota // 0
// 	Confirmed                    // 1
// 	Prepared                     // 2
// 	Delivered                    // 3
// )

type OrderStatus string

const (
	Received  OrderStatus = "received"
	Confirmed OrderStatus = "confirmed"
	Prepared  OrderStatus = "prepared"
	Delivered OrderStatus = "delivered"
)

func changeOrderStatus(status OrderStatus) {
	fmt.Println("changing order status to", status)
}

func main() {
	changeOrderStatus(Prepared)
	// changing order status to prepared
}
