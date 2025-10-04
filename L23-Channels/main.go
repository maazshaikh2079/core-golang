// package main

// import "fmt"

// func main() {

// 	messageChan := make(chan string)

// 	go func() {
// 		messageChan <- "ping"
// 	}()

// 	msg := <-messageChan

// 	fmt.Println(msg)

// }

// // Ouput
// // ping

///////////////////////////////////////////////////////////////

// package main

// import (
// 	"fmt"
// 	"time"
// )

// // func processNum(numChan chan int) {
// func processNum(numChan <-chan int) {
// 	fmt.Println("processing number", <-numChan)
// }

// func main() {
// 	numChan := make(chan int)

// 	go processNum(numChan)
// 	// processing number 5

// 	numChan <- 5

// 	time.Sleep(time.Second * 2)
// }

// // Output:-
// // processing number 5

///////////////////////////////////////////////////////////////

// package main

// import (
// 	"fmt"
// 	"math/rand"
// 	"time"
// )

// func processNum(numChan <-chan int) {
// 	// for {
// 	// 	fmt.Println("processing number", <-numChan)
// 	// }
// 	// OR
// 	for num := range numChan {
// 		fmt.Println("processing number", num)
// 	}
// }

// func main() {
// 	numChan := make(chan int)

// 	go processNum(numChan)
// 	// processing number 5
// 	// processing number 19
// 	// processing number 33
// 	// ...

// 	for {
// 		numChan <- rand.Intn(50)
// 		time.Sleep(time.Second * 1)
// 	}
// }

// // Output:-
// // processing number 5
// // processing number 19
// // processing number 33
// // ...

///////////////////////////////////////////////////////////////

// package main

// import "fmt"

// // func add(resultChan chan int, n1, n2 int) {
// func add(resultChan chan<- int, n1, n2 int) {
// 	resultChan <- (n1 + n2)
// }

// func main() {
// 	resultChan := make(chan int)
// 	go add(resultChan, 12, 4)
// 	sum := <-resultChan
// 	fmt.Println(sum) // 16
// }

// // Output:-
// // 16

///////////////////////////////////////////////////////////////

// package main

// import "fmt"

// func task(statusChan chan<- bool) {
// 	defer func() { statusChan <- true }()
// 	fmt.Println("processing...")
// }

// func main() {
// 	statusChan := make(chan bool)
// 	go task(done)
// 	// processing...
// 	<-statusChan
// }

// // output :-
// // processing...

///////////////////////////////////////////////////////////////

// package main

// import (
// 	"fmt"
// 	"time"
// )

// func emailSender(emailChan <-chan string, statusChan chan<- bool) {
// 	defer func() { statusChan <- true }()

// 	// receiving email-ids from emailChan
// 	fmt.Println("receiving email-ids from emailChan...")
// 	for email := range emailChan {
// 		fmt.Println("sending email to:", email)
// 		time.Sleep(time.Second * 1)
// 	}
// }

// func main() {
// 	emailChan := make(chan string, 5)
// 	statusChan := make(chan bool)

// 	go emailSender(emailChan, statusChan)

// 	// sending email-ids to emailChan
// 	// emailChan <- "1@example.com"
// 	// emailChan <- "2@example.com"
// 	// emailChan <- "3@example.com"
// 	// emailChan <- "4@example.com"
// 	// emailChan <- "5@example.com"
// 	for i := 1; i <= 5; i++ {
// 		emailChan <- fmt.Sprintf("%d@example.com", i)
// 	}
// 	fmt.Println("sent all email-ids to emailChan")

// 	close(emailChan)
// 	fmt.Println("emailChan closed")

// 	// <-statusChan
// 	status := <-statusChan

// 	if status { // status == true
// 		fmt.Println("task completed")
// 	}
// }

// // Output :-
// // sent all email-ids to emailChan
// // emailChan closed
// // receiving email-ids from emailChan...
// // sending email to: 1@example.com
// // sending email to: 2@example.com
// // sending email to: 3@example.com
// // sending email to: 4@example.com
// // sending email to: 5@example.com
// // task completed

///////////////////////////////////////////////////////////////

package main

import "fmt"

func main() {
	chan1 := make(chan int)
	chan2 := make(chan string)

	go func() { chan1 <- 19 }()
	go func() { chan2 <- "maaz" }()

	for i := 0; i < 2; i++ {
		select {
		case chan1Data := <-chan1:
			fmt.Println("received data from chan1:", chan1Data)
		case chan2Data := <-chan2:
			fmt.Println("received data from chan2:", chan2Data)
		}
	}

}

// Output :-
// received data from chan2: maaz
// received data from chan1: 19
