package piscine

// IterativeFactorial calculates the factorial of a given number iteratively.
// If the number is negative or the result overflows int, it returns 0.
func IterativeFactorial(nb int) int {
	// There is no facrorial for negative numbers
	if nb < 0 {
		return 0
	}

	result := 1
	for i := 1; i <= nb; i++ {
		// Check for potential overflow before multiplying
		if result > (int(^uint(0)>>1) / i) {
			return 0
		}
		result *= i
	}
	return result
}
