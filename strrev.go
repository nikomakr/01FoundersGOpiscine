package piscine

// StrRev reverses a string and returns the reversed version.
func StrRev(s string) string {
	// Convert the string to a slice of runes.
	// Runes handle multi-byte characters like é, 😊, etc.
	runes := []rune(s)

	// Reverse the rune slice in place using two-pointer approach.
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i] // Swap runes
	}

	// Convert the reversed rune slice back to a string and return it.
	return string(runes)
}
