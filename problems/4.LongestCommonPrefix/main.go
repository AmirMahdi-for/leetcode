package main

import "fmt"

func longestCommonPrefix(strs []string) string {

	keys := make(map[string]int)
	var str string

	for _, i := range strs {
		for _, j := range i {
			_, ok := keys[string(j)]
			if !ok {
				keys[string(j)] = 0
			} else {
				keys[string(j)] = keys[string(j)] + 1
			}
		}
	}

	max := 0

	for _, v := range keys {
		if v > max {
			max = v
		}
	}

	if max == 0 {
		str = ""
		return str
	}

	for key, value := range keys {
		if value == max {
			str = key + str
		}
	}
	return str
}

func main() {
	strs := []string{"dog","racecar","car"}
	fmt.Println(longestCommonPrefix(strs))
}
