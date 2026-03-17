package main

import "fmt"

func findMissing(numbers []int, n int)int{

	//Expected Sum
	expectedSum := n * (n+1)/2

	//Actual sum
	actualSum := 0
	for _, num := range numbers{
		actualSum += num
	}

	//difference
	return expectedSum - actualSum
}

func main(){
	numbers := []int{1,2,4}
	n := 4//highest number in the list

	missing := findMissing(numbers, n)
	fmt.Println("Missing Number is ", missing)
}