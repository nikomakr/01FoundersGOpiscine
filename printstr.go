package piscine

import (
	"github.com/01-edu/z01"
)

// PrintStr prints each character of a string one by one
// using the z01.PrintRune function.
func PrintStr(s string) {
	// Iterate over the string using a range loop.
	// In Go, ranging over a string returns runes (Unicode code points),
	// not raw bytes. This is important for correct character printing.
	for _, r := range s {
		// PrintRune prints a single rune to the output.
		z01.PrintRune(r)
	}
}
