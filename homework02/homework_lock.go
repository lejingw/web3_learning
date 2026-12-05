package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func main() {
	mutex := sync.Mutex{}

	wg := sync.WaitGroup{}
	count := 0
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for i := 0; i < 1000; i++ {
				mutex.Lock()
				count++
				mutex.Unlock()
			}
		}(i)
	}
	wg.Wait()
	fmt.Println("count:", count)

	count2 := atomic.Int32{}
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for i := 0; i < 1000; i++ {
				count2.Add(1)
			}
		}(i)
	}
	wg.Wait()
	fmt.Println("count2:", count2.Load())
}
