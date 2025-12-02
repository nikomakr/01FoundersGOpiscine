package piscine

// Index returns the index of the first occurrence of toFind in s.
// If toFind is empty, returns 0.
// If toFind is not found, returns -1.
//
// Implemented with a simple brute-force substring search using only builtins.
func Index(s string, toFind string) int {
	// If toFind is empty, by convention return 0 (first position).
	if toFind == "" {
		return 0
	}

	ls := len(s)
	lt := len(toFind)

	// If toFind is longer than s, it can't be found.
	if lt > ls {
		return -1
	}

	// Try each possible starting index i in s.
	for i := 0; i <= ls-lt; i++ {
		j := 0
		// Compare characters one by one
		for ; j < lt; j++ {
			if s[i+j] != toFind[j] {
				break
			}
		}
		// if we matched all characters (j == lt), return starting index i
		if j == lt {
			return i
		}
	}
	// not found
	return -1
}
