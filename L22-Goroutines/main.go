package main

import (
	"fmt"
	"sync"
)

func task(i int, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("task no.:", i, "completed")
}

func main() {
	var wg sync.WaitGroup

	for i := 1; i <= 10; i++ {
		wg.Add(1)
		go task(i, &wg)
	}

	wg.Wait()
}

// Output:-
// task no.: 10 completed
// task no.: 2 completed
// task no.: 3 completed
// task no.: 7 completed
// task no.: 5 completed
// task no.: 1 completed
// task no.: 6 completed
// task no.: 9 completed
// task no.: 8 completed
// task no.: 4 completed
