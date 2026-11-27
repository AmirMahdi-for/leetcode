package main

import "fmt"

func hasDuplicate(nums []int) bool {
	myMap := make(map[int]bool)
	var exist bool

	for _, v := range nums {
		_, ok := myMap[v]
		if !ok {
			fmt.Println("sy hi")
			myMap[v] = false
		} else {
			myMap[v] = true
			exist = true
			return exist
		}
	}

	return exist
}

func main() {
	nums := []int{1, 2, 3}
	fmt.Println(hasDuplicate(nums))
}
