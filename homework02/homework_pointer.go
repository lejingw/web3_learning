package main

import "fmt"

func Increase(x *int) {
	*x += 10
}

func Increase2(x *[]int) {
	if x == nil {
		return
	}

	for i, v := range *x {
		(*x)[i] += v
	}
}

func main() {
	x := 5
	Increase(&x)
	fmt.Println(x) // Output: 15

	arr := []int{1, 2, 3}
	Increase2(&arr)
	fmt.Println(arr) // Output: [2, 4, 6]
}
