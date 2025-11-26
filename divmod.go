package piscine

// DivMod takes two integers a and b,
// and stores the result of integer division (a / b)
// inside the variable pointed to by div,
// and the remainder (a % b) inside the variable pointed to by mod.
func DivMod(a int, b int, div *int, mod *int) {
	// Perform integer division
	*div = a / b

	// Store the remainder of the division
	*mod = a % b
}
