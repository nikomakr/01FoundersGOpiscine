package main

import (
	"fmt"

	"piscine"
)

func main() {
	s := []int{5, 4, 2, 3, 1, 0}
	piscine.SortIntegerTable(s)
	fmt.Println(s)
}
