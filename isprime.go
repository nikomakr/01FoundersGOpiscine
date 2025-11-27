package piscine

func IsPrime(nb int) bool {
	// Rule: only numbers greater than 1 can be prime
	if nb <= 1 {
		return false
	}

	// 2 is a prime number
	if nb == 2 {
		return true
	}

	// Any other even number is NOT prime
	if nb%2 == 0 {
		return false
	}

	// Check odd divisors from 3 to sqrt(nb)
	// i * i <= nb avoids calling math.Sqrt() (not allowed anyway)
	for i := 3; i*i <= nb; i += 2 {
		if nb%i == 0 {
			return false
		}
	}

	return true
}
