package piscine

// AlphaCount counts letters from the Latin alphabet (A-Z and a-z) in s.
// It returns the number of alphabetic letters found.
func AlphaCount(s string) int {
	count := 0
	for _, r := range s {
		// Only count ASCII Latin letters: 'A'..'Z' and 'a'..'z'
		if (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') {
			count++
		}
	}
	return count
}
