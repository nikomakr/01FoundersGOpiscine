package piscine

// BasicAtoi2 converts a numeric string into an integer.
// Returns 0 if the string contains any non-digit characters.
// Doesn't handle the signs of + and -.
func BasicAtoi2(s string) int {
	result := 0

	for i := 0; i < len(s); i++ {
		c := s[i]

		if c < '0' || c > '9' {
			return 0
		}

		// Convert ASCII character to integer and add to result
		result = result*10 + int(c-'0')
	}

	return result
}
