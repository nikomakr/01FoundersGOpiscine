package piscine

func RecursiveFactorial(nb int) int {
	// Reject impossible or overflowing inputs
	if nb < 0 || nb > 20 {
		return 0
	}

	if nb == 0 || nb == 1 {
		return 1
	}
	// Recursive case
	return nb * RecursiveFactorial(nb-1)
}
