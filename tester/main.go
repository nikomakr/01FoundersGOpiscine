package main

import (
	"fmt"
	"math"

	"piscine"
)

func main() {
	// Test with min and max int values
	fmt.Println("MinInt:", math.MinInt, "=>", piscine.RecursiveFactorial(math.MinInt))
	fmt.Println("MaxInt:", math.MaxInt, "=>", piscine.RecursiveFactorial(math.MaxInt))
}
