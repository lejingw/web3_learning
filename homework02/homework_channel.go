package main

import (
	"fmt"
)

// 奇偶数协程
func main() {
	var job = make(chan int)
	defer func() {
		for result := range job {
			println(result)
		}
	}()
	go func() {
		defer close(job)
		for i := 0; i < 10; i++ {
			job <- i
		}
	}()

	var job2 = make(chan int, 10)
	go func() {
		defer close(job2)
		for i := 0; i < 100; i++ {
			job2 <- i
		}
	}()
	for result := range job2 {
		println(result)
	}
	fmt.Println("-----------finish-----------")
}
