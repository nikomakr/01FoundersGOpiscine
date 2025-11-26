package piscine

// UltimateDivMod takes two pointers to integers.
// It replaces the value of *a with the integer division result
// and replaces the value of *b with the remainder.
//
// Example:
// a = 13, b = 2
// *a becomes 6 (13 / 2)
// *b becomes 1 (13 % 2)
func UltimateDivMod(a *int, b *int) {
	// Store original values before modifying them
	dividend := *a
	divisor := *b

	// Integer division result
	*a = dividend / divisor

	// Remainder of division
	*b = dividend % divisor
}
