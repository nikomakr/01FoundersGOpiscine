package piscine

func Atoi(s string) int {
	if len(s) == 0 {
		return 0
	}

	sign := 1 // As that variable is a helper to assign a pos/neg sign then we imitialise it with 1 as it will be used for multiplying
	start := 0

	if s[0] == '-' {
		sign = -1
		start = 1 // Check the for loop below
	} else if s[0] == '+' {
		start = 1
	}

	result := 0

	for i := start; i < len(s); i++ {
		c := s[i] // Copies one by one
		if c < '0' || c > '9' {
			return 0
		}
		result = result*10 + int(c-'0')
	}

	return result * sign
}
