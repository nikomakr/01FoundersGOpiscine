package piscine

import "github.com/01-edu/z01"

// PrintNbr prints an integer n using only z01.PrintRune
func PrintNbr(n int) {
	// Step 1: handle negative numbers
	if n < 0 {
		z01.PrintRune('-')
		// For the minimum int (-2147483648), -n overflows, so we use recursion carefully
		if n == -2147483648 { // int minimum
			PrintNbr(214748364) // print all digits except last one
			z01.PrintRune('8')  // last digit
			return
		}
		n = -n
	}

	// Step 2: handle numbers with more than one digit
	if n >= 10 {
		PrintNbr(n / 10) // print all digits except last one
	}

	// Step 3: print the last digit
	z01.PrintRune(rune('0' + n%10))
}
