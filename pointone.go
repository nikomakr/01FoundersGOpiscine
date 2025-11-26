package piscine

// PointOne takes a pointer to an int (n *int)
// and sets the value stored at that memory address to 1.
func PointOne(n *int) {
	// The * operator dereferences the pointer,
	// meaning it lets us access or modify the value
	// stored at that memory location.
	*n = 1
}
