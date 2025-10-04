package main

import "fmt"

// interface
type paymenter interface {
	// interface function declaration
	pay(amount float32)
}

// class
type payment struct {
	// data member
	gateway paymenter
}

// constructor
func newPayment(gateway paymenter) *payment {
	newPayment := payment{
		gateway: gateway,
	}
	return &newPayment
}

// member function
func (p payment) makePayment(amount float32) {
	p.gateway.pay(amount)
}

// class
type razorpay struct{}

// interface member function
func (r razorpay) pay(amount float32) {
	fmt.Println("making payment using razorpay -> amount:", amount)
}

// class
type stripe struct{}

// interface member function
func (s stripe) pay(amount float32) {
	fmt.Println("making payment using stripe -> amount:", amount)
}

// for unit testing
// class
type fakepayment struct{}

// interface member function
func (f fakepayment) pay(amount float32) {
	fmt.Println("making fake payment for testing -> amount:", amount)
}

func main() {
	// razorpayGw := razorpay{}
	// newPayment := payment{
	// 	gateway: razorpayGw,
	// }
	// newPayment.makePayment(100)

	razorpayGw := razorpay{}
	payment1 := newPayment(razorpayGw)
	payment1.makePayment(100)
	// making payment using razorpay -> amount: 100
	fmt.Println()

	stripeGw := stripe{}
	payment2 := newPayment(stripeGw)
	payment2.makePayment(200)
	// making payment using stripe -> amount: 200
	fmt.Println()

	fakepaymentGw := fakepayment{}
	payment3 := newPayment(fakepaymentGw)
	payment3.makePayment(300)
	// making fake payment for testing -> amount: 300
	fmt.Println()
}
 