package piscine

import "github.com/01-edu/z01"

func PrintComb2() {
	i := 0
	j := 1
	for i <= 98 {
		// print first number
		z01.PrintRune(rune('0' + i/10))
		z01.PrintRune(rune('0' + i%10))
		z01.PrintRune(' ')
		// print second number
		z01.PrintRune(rune('0' + j/10))
		z01.PrintRune(rune('0' + j%10))
		// print comma-space except last combination
		if i != 98 || j != 99 {
			z01.PrintRune(',')
			z01.PrintRune(' ')
		}

		// move to next combination
		if j < 99 {
			j++
		} else {
			i++
			j = i + 1
		}
	}
	z01.PrintRune('\n')
}
