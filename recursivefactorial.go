package piscine

// RecursiveFactorial returns nb! using recursion,
// but first determines the maximum safe n using recursive overflow checking.
func RecursiveFactorial(nb int) int {
	maxN := maxSafeFactorial() // dynamically computed limit

	if nb < 0 || nb > maxN {
		return 0
	}
	return factorial(nb)
}

// factorial computes nb! recursively (safe because nb <= maxN).
func factorial(nb int) int {
	if nb == 0 || nb == 1 {
		return 1
	}
	return nb * factorial(nb-1)
}

// maxSafeFactorial finds the maximum n such that n! fits in int.
// It uses recursion and int64 to detect overflow safely.
func maxSafeFactorial() int {
	return findLimit(1, 1)
}

// findLimit recursively tests (n+1) * current until it stops fitting in int.
func findLimit(n int, current int64) int {
	next := int64(n+1) * current

	// If next factorial overflows int, return n as the limit
	if next > int64(^uint(0)>>1) {
		return n
	}
	return findLimit(n+1, next)
}
