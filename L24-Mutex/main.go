// // Without Mutex

// package main

// import (
// 	"fmt"
// 	"sync"
// )

// type post struct {
// 	views int
// }

// func (p *post) increment(wg *sync.WaitGroup) {
// 	defer wg.Done()
// 	p.views += 1
// }

// // Note: The operation `p.views += 1` is not atomic.
// // If two goroutines run `p.views += 1` simultaneously, one update can overwrite the other.
// // Example:
// // Goroutine A reads 50, adds 1 → 51.
// // Goroutine B also reads 50, adds 1 → 51.
// // Both write 51 → you lost one increment.
// // That’s why you may get 99(or less) instead of 100.

// func main() {
// 	var wg sync.WaitGroup

// 	myPost := post{views: 0}

// 	for i := 0; i < 100; i++ {
// 		wg.Add(1)
// 		go myPost.increment(&wg)
// 	}

// 	wg.Wait()

// 	fmt.Println(myPost.views)
// }

// // Output:-
// // 97

//////////////////////////////////////////////////////////////

// With Mutex

package main

import (
	"fmt"
	"sync"
)

type post struct {
	views int
	mu    sync.Mutex
}

func (p *post) increment(wg *sync.WaitGroup) {
	defer func() {
		p.mu.Unlock()
		wg.Done()
	}()

	p.mu.Lock()
	p.views += 1
}

func main() {
	var wg sync.WaitGroup

	myPost := post{
		views: 0,
	}

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go myPost.increment(&wg)
	}

	wg.Wait()

	fmt.Println(myPost.views)
}

// Output:-
// 100
