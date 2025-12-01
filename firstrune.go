package piscine


func FirstRune(s string) rune {

	// Converts the string into a slice of runes, handles UTF-8 characters.
	runes := []rune(s)

	// We assume input is non-empty!
	return runes[0]
}
