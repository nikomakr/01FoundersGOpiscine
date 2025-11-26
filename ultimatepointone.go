package piscine

// UltimatePointOne takes a pointer to a pointer to a pointer to an int
// and sets the underlying int value to 1.
//
// Conceptually:
// ***int -> **int -> *int -> int
// We "follow" the pointers until we reach the int.
func UltimatePointOne(n ***int) {
	// *n gives **int
	// **n gives *int
	// ***n gives int (the value), but since we want to SET the value,
	// we assign through **n (which is a *int)
	***n = 1
}
