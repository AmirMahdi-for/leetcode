package main

import (
	"fmt"
)

func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}

	myMap := make(map[rune]int)

	for _, char := range s {
		myMap[char]++
	}

	for _, char := range t {
		myMap[char]--

		if myMap[char] < 0 {
			return false
		}
	}

	return true
}

func main() {
	s := "bbcc"
	t := "bbcc"

	fmt.Println(isAnagram(s, t))
}
