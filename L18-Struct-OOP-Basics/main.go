package main

import (
	"fmt"
	"time"
)

// class
type customer struct {
	// data members :-
	id    string
	name  string
	phone string
}

// constructor
func newCustomer(id, name, phone string) *customer {

	newCustomer := customer{
		id:    id,
		name:  name,
		phone: phone,
	}

	return &newCustomer
}

// member functions:-
func (c customer) getCustomerId() string {
	return c.id
}

func (c *customer) setPhoneNo(phone string) {
	c.phone = phone
}

// class
type order struct {
	// data members :-
	id     string
	amount float32
	status string
	customer
	createdAt time.Time // nanoseconds for precision
}

// constructor
func newOrder(id string, amount float32, status string, custId string, name string, phone string) *order {

	newOrder := order{
		id:        id,
		amount:    amount,
		status:    status,
		customer:  *newCustomer(custId, name, phone),
		createdAt: time.Now().Local(), // nanoseconds for precision
	}

	return &newOrder
}

// member functions :-
func (o order) getOrderId() string {
	return o.id
}

func (o *order) setStatus(status string) {
	o.status = status
}

// main function
func main() {

	order1 := *newOrder("o1", 400.00, "delivered", "c1", "maaz", "1234567890")

	fmt.Println("order1 =", order1)
	// order1 = {o1 400 delivered {c1 maaz 1234567890} {398204600 63894867772 0x7ff733190f80}}
	fmt.Println()

	order2 := newOrder("o2", 200.00, "cancled", "c2", "naaz", "0987654321")

	fmt.Println("order2 =", order2)
	// order2 = &{o2 200 cancled {c2 naaz 0987654321} {398204600 63894867772 0x7ff733190f80}}
	fmt.Println()

	fmt.Println("order2.id =", order2.getOrderId()) // order2.id = o2
	fmt.Println()

	order2.setStatus("delivered")
	fmt.Println("order2.status =", order2.status) // order2.status = delivered
	fmt.Println("order2 =", order2)
	// order2 = &{o2 200 delivered {c2 naaz 0987654321} {398204600 63894867772 0x7ff733190f80}}
	fmt.Println()

	fmt.Println("order2.customer.id =", order2.customer.getCustomerId()) // order2.customer.id = c2
	fmt.Println()

	order2.customer.setPhoneNo("8213476890")
	fmt.Println("order2.customer.phone =", order2.customer.phone) // order2.customer.phone = 8213476890
	fmt.Println("order2.customer =", order2.customer)
	// order2.customer = {c2 naaz 8213476890}
	fmt.Println("order2 =", order2)
	// order2 = &{o2 200 delivered {c2 naaz 8213476890} {398204600 63894867772 0x7ff733190f80}}
}

// OUTPUT:-

// order1 = {o1 400 delivered {c1 maaz 1234567890} {398204600 63894867772 0x7ff733190f80}}

// order2 = &{o2 200 cancled {c2 naaz 0987654321} {398204600 63894867772 0x7ff733190f80}}

// order2.id = o2

// order2.status = delivered
// order2 = &{o2 200 delivered {c2 naaz 0987654321} {398204600 63894867772 0x7ff733190f80}}

// order2.customer.id = c2

// order2.customer.phone = 8213476890
// order2.customer = {c2 naaz 8213476890}
// order2 = &{o2 200 delivered {c2 naaz 8213476890} {398204600 63894867772 0x7ff733190f80}}
