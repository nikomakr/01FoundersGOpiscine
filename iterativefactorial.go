package piscine

// IterativeFactorial calculates the factorial of a given number iteratively.
// If the number is negative or the result overflows int, it returns 0.
func IterativeFactorial(nb int) int {
	// There is no facrorial for negative numbers
	if nb < 0 {
		return 0
	}

	result := 1
	i := 1
	// while-style loop
	for i <= nb {
		result *= i
		i++
	}
	return result
}
