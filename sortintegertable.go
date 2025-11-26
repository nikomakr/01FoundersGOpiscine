package piscine

// SortIntegerTable reorders a slice of integers in ascending order
func SortIntegerTable(table []int) {
	// Simple sorting algorithm: Bubble Sort
	n := len(table)
	for i := 0; i < n-1; i++ { // Loop over each element
		for j := 0; j < n-1-i; j++ { // Compare each element with the next
			if table[j] > table[j+1] { // If out of order, swap them
				table[j], table[j+1] = table[j+1], table[j]
			}
		}
	}
}
