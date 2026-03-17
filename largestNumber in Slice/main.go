package main

import "fmt"

func largest(a []int) int {
	max := a[0]

	for _, v := range a {
		if v > max {
			max = v
		}
	}
	return max
}

func main() {
	fmt.Println(largest([]int{1,2,3,4,5}))
}