package piscine

import "github.com/01-edu/z01"

func PrintComb2() {
	var rec func(i, j int)
	printNumber := func(n int) {
		z01.PrintRune(rune('0' + n/10))
		z01.PrintRune(rune('0' + n%10))
	}

	rec = func(i, j int) {
		if i > 98 {
			z01.PrintRune('\n')
			return
		}
		printNumber(i)
		z01.PrintRune(' ')
		printNumber(j)
		if i != 98 || j != 99 {
			z01.PrintRune(',')
			z01.PrintRune(' ')
		}

		if j < 99 {
			rec(i, j+1)
		} else {
			rec(i+1, i+2)
		}
	}

	rec(0, 1)
}
