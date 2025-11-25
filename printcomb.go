package piscine

import "github.com/01-edu/z01"

// Recursive solution
func PrintComb() {
	// In GO you cannot do this:
	// x := func() {
	// x() // ❌ Go says: “I don’t know x yet!”
	// }
	var generate func(start rune, depth int, combo [3]rune)

	generate = func(start rune, depth int, combo [3]rune) {
		// Base case: 3 digits selected → print it
		if depth == 3 {
			z01.PrintRune(combo[0])
			z01.PrintRune(combo[1])
			z01.PrintRune(combo[2])

			// avoid printing comma after 789
			if !(combo[0] == '7' && combo[1] == '8' && combo[2] == '9') {
				z01.PrintRune(',')
				z01.PrintRune(' ')
			}
			return
		}

		// Recursive generation: choose next digit
		for d := start; d <= '9'; d++ {
			combo[depth] = d
			// Next digit must be higher (strict order)
			generate(d+1, depth+1, combo)
		}
	}

	var buffer [3]rune
	generate('0', 0, buffer)

	z01.PrintRune('\n')
}
