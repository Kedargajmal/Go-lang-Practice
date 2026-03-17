package main

import "fmt"

func countFreq(s string) {
	counts := make(map[rune]int)

	for _, char := range s {
		counts[char]++
	}

	for char, count := range counts {
		fmt.Printf("%c : %d\n", char, count)
	}
}

func main() {
	countFreq("Kedar")
}
