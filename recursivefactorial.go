package piscine

// RecursiveFactorial returns the factorial of nb recursively.
// If nb is negative, it returns 0.
func RecursiveFactorial(nb int) int {
	if nb == 0 || nb == 1 {
		return 1
	}
	if nb > 1 {
		return nb * RecursiveFactorial(nb-1) // Recursive step given by 01Edu
	}
	return 0 // Error handling
}
