package piscine

import "github.com/01-edu/z01"

// PrintCombN prints all possible combinations of n different digits in ascending order
func PrintCombN(n int) {
	// Create a slice to store the current combination of digits
	combination := make([]int, n)

	// Initialize the first combination (0, 1, 2, ..., n-1)
	for i := 0; i < n; i++ {
		combination[i] = i
	}

	// Track if this is the first combination (to handle comma placement)
	isFirst := true

	// Generate all combinations using backtracking approach
	generateCombinations(combination, 0, n, &isFirst)
}

// generateCombinations recursively generates all valid combinations
// combination: current combination being built
// position: current position we're filling
// n: total number of digits in combination
// isFirst: pointer to track if we need to print comma before this combination
func generateCombinations(combination []int, position int, n int, isFirst *bool) {
	// Base case: if we've filled all positions, print the combination
	if position == n {
		printCombination(combination, isFirst)
		return
	}

	// Determine the starting digit for this position
	// If it's the first position, start from 0
	// Otherwise, start from the previous digit + 1 to maintain ascending order
	start := 0
	if position > 0 {
		start = combination[position-1] + 1
	}

	// Try all possible digits from start to 9
	// The upper limit ensures we have enough digits left for remaining positions
	// Formula: 9 - (n - position - 1) ensures we can fill remaining positions
	for digit := start; digit <= 9-(n-position-1); digit++ {
		combination[position] = digit
		generateCombinations(combination, position+1, n, isFirst)
	}
}

// printCombination prints a single combination with proper formatting
// Prints ", " before each combination except the first one
func printCombination(combination []int, isFirst *bool) {
	// Print comma and space before all combinations except the first
	if !*isFirst {
		z01.PrintRune(',')
		z01.PrintRune(' ')
	}
	*isFirst = false

	// Print each digit in the combination
	for _, digit := range combination {
		z01.PrintRune(rune(digit + '0')) // Convert int to its ASCII character
	}
}
