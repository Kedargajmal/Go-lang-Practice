package main

import "fmt"

func isPalindrome(s string) bool {
	runes := []rune(s)
	lenght := len(runes)

	for i := 0; i < lenght/2; i++ {
		if runes[i] != runes[lenght-1-i] {
			return false
		}
	}
	return true
}

func main() {
	fmt.Println(isPalindrome("gfg"))
}