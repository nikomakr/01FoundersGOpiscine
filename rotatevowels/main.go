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

	for ai, arg := range args {
		// Extract vowels from this argument only
		var vowels []rune
		for _, r := range arg {
			if vowelMap[r] {
				vowels = append(vowels, r)
			}
		}

		// Reverse vowels slice
		for i, j := 0, len(vowels)-1; i < j; i, j = i+1, j-1 {
			vowels[i], vowels[j] = vowels[j], vowels[i]
		}

		// Replace vowels with reversed ones
		runes := []rune(arg)
		idx := 0
		for ri, r := range runes {
			if vowelMap[r] {
				runes[ri] = vowels[idx]
				idx++
			}
		}

		// Print the modified argument
		for _, r := range runes {
			z01.PrintRune(r)
		}

		// Print space between arguments (but not after the last one)
		if ai != len(args)-1 {
			z01.PrintRune(' ')
		}
	}
	z01.PrintRune('\n')
}
