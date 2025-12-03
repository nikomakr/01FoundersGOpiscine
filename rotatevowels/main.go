package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		z01.PrintRune('\n')
		return
	}
	vowelMap := map[rune]bool{
		'a': true, 'e': true, 'i': true, 'o': true, 'u': true,
		'A': true, 'E': true, 'I': true, 'O': true, 'U': true,
	}
	var vowels []rune
	for _, a := range args {
		for _, r := range a {
			if vowelMap[r] {
				vowels = append(vowels, r)
			}
		}
	}
	if len(vowels) == 0 {
		// print arguments unchanged
		for i, a := range args {
			for _, r := range a {
				z01.PrintRune(r)
			}
			if i != len(args)-1 {
				z01.PrintRune(' ')
			}
		}
		z01.PrintRune('\n')
		return
	}
	// reverse vowels slice
	i, j := 0, len(vowels)-1
	for i < j {
		vowels[i], vowels[j] = vowels[j], vowels[i]
		i++
		j--
	}
	idx := 0
	for ai, a := range args {
		runes := []rune(a)
		for ri, r := range runes {
			if vowelMap[r] {
				runes[ri] = vowels[idx]
				idx++
			}
		}
		for _, r := range runes {
			z01.PrintRune(r)
		}
		if ai != len(args)-1 {
			z01.PrintRune(' ')
		}
	}
	z01.PrintRune('\n')
}
